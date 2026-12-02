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
		Type:        "time.timer",
		Title:       "Timer",
		Description: "Fires an event after the specified duration",
		ParamsSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"duration": {
					Title:       "Duration",
					Description: "time before the timer fires",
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
				return nil, fmt.Errorf("time.timer duration error: %w", err)
			}
			duration, err := time.ParseDuration(durationStr)
			if err != nil {
				return nil, fmt.Errorf("time.timer duration error: %w", err)
			}
			return &TimeTimer{Duration: duration, config: config, logger: CreateLogger(config)}, nil
		},
	})
}

type TimeTimer struct {
	config   config.ModuleConfig
	Duration time.Duration
	ctx      context.Context
	router   routing.Router
	timer    *time.Timer
	logger   *slog.Logger
	cancel   context.CancelFunc
	mu       sync.Mutex
}

func (t *TimeTimer) Start(ctx context.Context, router routing.Router) error {
	t.logger.Debug("running")
	t.mu.Lock()
	t.router = router
	moduleContext, cancel := context.WithCancel(ctx)
	t.ctx = moduleContext
	t.cancel = cancel

	t.timer = time.NewTimer(t.Duration)
	t.mu.Unlock()
	for t.ctx.Err() == nil {
		select {
		case <-t.ctx.Done():
			return nil
		case time := <-t.timer.C:
			if t.router != nil {
				t.router.HandleInput(t.ctx, t.config.Id, time)
			}
		}
	}
	<-t.ctx.Done()
	t.logger.Debug("done")
	return nil
}

func (t *TimeTimer) Stop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.cancel != nil {
		defer t.cancel()
	}
	if t.timer != nil {
		t.timer.Stop()
	}
}
