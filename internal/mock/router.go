package mock

import (
	"context"

	"github.com/jwetzell/showbridge-go/routing"
)

type TestRouter struct {
	handler func(ctx context.Context, sourceId string, payload any) (bool, []routing.RouteIOError)
}

func (r *TestRouter) HandleInput(ctx context.Context, sourceId string, payload any) (bool, []routing.RouteIOError) {
	return r.handler(ctx, sourceId, payload)
}

func NewTestRouter(handler func(ctx context.Context, sourceId string, payload any) (bool, []routing.RouteIOError)) *TestRouter {
	return &TestRouter{
		handler: handler,
	}
}
