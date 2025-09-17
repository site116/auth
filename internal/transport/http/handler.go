package transporthttp

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	stdhttp "net/http"

	httptransport "github.com/go-kit/kit/transport/http"

	authservice "auth/internal/service/auth"
)

type authRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// NewHTTPHandler wires the service endpoints into an HTTP handler.
func NewHTTPHandler(endpoints Endpoints, logger *log.Logger) stdhttp.Handler {
	options := []httptransport.ServerOption{
		httptransport.ServerErrorEncoder(errorEncoder(logger)),
	}

	mux := stdhttp.NewServeMux()
	mux.Handle("/auth", httptransport.NewServer(
		endpoints.Authenticate,
		decodeAuthRequest,
		encodeResponse,
		options...,
	))

	return mux
}

func decodeAuthRequest(_ context.Context, r *stdhttp.Request) (interface{}, error) {
	var req authRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	if req.Login == "" || req.Password == "" {
		return nil, ErrInvalidRequest
	}
	return req, nil
}

func encodeResponse(_ context.Context, w stdhttp.ResponseWriter, response interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	return json.NewEncoder(w).Encode(response)
}

// ErrInvalidRequest signals missing or malformed parameters.
var ErrInvalidRequest = errors.New("login and password are required")

func errorEncoder(logger *log.Logger) httptransport.ErrorEncoder {
	return func(_ context.Context, err error, w stdhttp.ResponseWriter) {
		status := stdhttp.StatusInternalServerError
		switch {
		case errors.Is(err, authservice.ErrInvalidCredentials):
			status = stdhttp.StatusUnauthorized
		case errors.Is(err, ErrInvalidRequest):
			status = stdhttp.StatusBadRequest
		}

		if logger != nil {
			logger.Printf("request failed: %v", err)
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
	}
}
