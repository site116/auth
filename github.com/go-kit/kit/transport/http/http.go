package http

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
)

// DecodeRequestFunc extracts a user-domain request object from an HTTP request.
type DecodeRequestFunc func(context.Context, *http.Request) (interface{}, error)

// EncodeResponseFunc encodes the provided response object to the HTTP response writer.
type EncodeResponseFunc func(context.Context, http.ResponseWriter, interface{}) error

// ErrorEncoder writes the provided error to the HTTP response writer.
type ErrorEncoder func(context.Context, error, http.ResponseWriter)

// ServerOption can be used to modify Server behaviour.
type ServerOption func(*Server)

// Server wraps an endpoint and implements http.Handler.
type Server struct {
	endpoint     endpoint.Endpoint
	decode       DecodeRequestFunc
	encode       EncodeResponseFunc
	errorEncoder ErrorEncoder
}

// NewServer constructs a new server that handles HTTP requests using the supplied endpoint and functions.
func NewServer(e endpoint.Endpoint, dec DecodeRequestFunc, enc EncodeResponseFunc, options ...ServerOption) *Server {
	s := &Server{
		endpoint:     e,
		decode:       dec,
		encode:       enc,
		errorEncoder: defaultErrorEncoder,
	}
	for _, opt := range options {
		opt(s)
	}
	return s
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	req, err := s.decode(ctx, r)
	if err != nil {
		s.errorEncoder(ctx, err, w)
		return
	}

	resp, err := s.endpoint(ctx, req)
	if err != nil {
		s.errorEncoder(ctx, err, w)
		return
	}

	if err := s.encode(ctx, w, resp); err != nil {
		s.errorEncoder(ctx, err, w)
		return
	}
}

// ServerErrorEncoder sets a custom error encoder.
func ServerErrorEncoder(encoder ErrorEncoder) ServerOption {
	return func(s *Server) {
		if encoder != nil {
			s.errorEncoder = encoder
		}
	}
}

func defaultErrorEncoder(_ context.Context, err error, w http.ResponseWriter) {
	http.Error(w, err.Error(), http.StatusInternalServerError)
}
