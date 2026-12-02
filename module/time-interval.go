package module

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/routing"
)

func init() {
	RegisterModule(ModuleRegistration{
		Type:        "time.interval",
		Title:       "Interval",
		Description: "Emits events at the specified time interval",
		ParamsSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"duration": {
					Title:       "Duration",
					Description: "time between emitted events",
					Type:        "string",
				},
			},
			Required:             []string{"duration"},
			AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		},
		New: func(config config.ModuleConfig) (routing.Module, error) {
			moduleParams := config.Params

			durationStr, err := moduleParams.GetString("duration")
			if err != nil {
				return nil, fmt.Errorf("time.interval duration error: %w", err)
			}
			duration, err := time.ParseDuration(durationStr)
			if err != nil {
				return nil, fmt.Errorf("time.interval duration error: %w", err)
			}
			return &TimeInterval{Duration: duration, config: config, logger: CreateLogger(config)}, nil
		},
	})
}

type TimeInterval struct {
	config   config.ModuleConfig
	Duration time.Duration
	ctx      context.Context
	router   routing.Router
	ticker   *time.Ticker
	logger   *slog.Logger
	cancel   context.CancelFunc
	mu       sync.Mutex
}

func (i *TimeInterval) Start(ctx context.Context, router routing.Router) error {
	i.logger.Debug("running")
	i.mu.Lock()
	i.router = router
	moduleContext, cancel := context.WithCancel(ctx)
	i.ctx = moduleContext
	i.cancel = cancel

	ticker := time.NewTicker(i.Duration)
	i.ticker = ticker
	i.mu.Unlock()

	for i.ctx.Err() == nil {
		select {
		case <-ticker.C:
			if i.router != nil {
				i.router.HandleInput(i.ctx, i.config.Id, time.Now())
			}
		default:
			continue
		}
	}
	<-i.ctx.Done()
	i.logger.Debug("done")
	return nil
}

func (i *TimeInterval) Stop() {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.cancel != nil {
		defer i.cancel()
	}
	if i.ticker != nil {
		i.ticker.Stop()
	}
}
