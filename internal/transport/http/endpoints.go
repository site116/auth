package transporthttp

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	authservice "auth/internal/service/auth"
)

// Endpoints collects the endpoints exposed by the transport layer.
type Endpoints struct {
	Authenticate endpoint.Endpoint
}

// MakeEndpoints constructs the service endpoints.
func MakeEndpoints(svc authservice.Service) Endpoints {
	return Endpoints{
		Authenticate: makeAuthenticateEndpoint(svc),
	}
}

func makeAuthenticateEndpoint(svc authservice.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(authRequest)
		return svc.Authenticate(ctx, req.Login, req.Password)
	}
}
