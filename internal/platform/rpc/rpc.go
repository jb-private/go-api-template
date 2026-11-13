package rpc

import "context"

type Server interface {
	Serve(context.Context) error
	Stop(context.Context) error
}
