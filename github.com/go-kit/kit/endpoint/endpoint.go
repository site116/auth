package endpoint

import "context"

// Endpoint is a function that represents a single RPC method.
type Endpoint func(ctx context.Context, request interface{}) (response interface{}, err error)
