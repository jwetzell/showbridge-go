package mock

import (
	"context"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/routing"
)

type TestProcessor struct {
	Config config.ProcessorConfig
}

func (p *TestProcessor) Process(next routing.ProcessFunc) routing.ProcessFunc {
	return func(ctx context.Context, wrappedPayload routing.WrappedPayload, moduleManager routing.ModuleManager, router routing.Router) (routing.WrappedPayload, error) {
		// NOTE(jwetzell): NOP
		return next(ctx, wrappedPayload, moduleManager, router)
	}
}
