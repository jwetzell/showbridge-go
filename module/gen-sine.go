package module

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/routing"
)

func init() {
	RegisterModule(ModuleRegistration{
		Type:        "gen.sine",
		Title:       "Sine Wave Generator",
		Description: "Emits sine wave values at the specified sample rate",
		ParamsSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"frequency": {
					Title:       "Frequency",
					Description: "frequency of the sine wave in Hz",
					Type:        "number",
				},
				"sampleRate": {
					Title:       "Sample Rate",
					Description: "number of samples per second",
					Type:        "integer",
				},
			},
			Required:             []string{"sampleRate", "frequency"},
			AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		},
		New: func(config config.ModuleConfig) (routing.Module, error) {
			moduleParams := config.Params

			sampleRate, err := moduleParams.GetInt("sampleRate")
			if err != nil {
				return nil, fmt.Errorf("gen.sine sampleRate error: %w", err)
			}
			frequency, err := moduleParams.GetFloat32("frequency")
			if err != nil {
				return nil, fmt.Errorf("gen.sine frequency error: %w", err)
			}

			dt := float64(frequency) / float64(sampleRate)

			if dt >= 1.0/2.0 {
				return nil, fmt.Errorf("gen.sine frequency too high for the given sample rate")
			}

			interval := time.Second / time.Duration(sampleRate)
			return &GenSine{Interval: interval, Dt: dt, config: config, logger: CreateLogger(config)}, nil
		},
	})
}

type GenSine struct {
	config   config.ModuleConfig
	Interval time.Duration
	ctx      context.Context
	router   routing.Router
	ticker   *time.Ticker
	logger   *slog.Logger
	cancel   context.CancelFunc
	Dt       float64
	t        float64
	mu       sync.Mutex
}

func (i *GenSine) Start(ctx context.Context, router routing.Router) error {
	i.logger.Debug("running")
	i.mu.Lock()
	i.router = router
	moduleContext, cancel := context.WithCancel(ctx)
	i.ctx = moduleContext
	i.cancel = cancel

	ticker := time.NewTicker(i.Interval)
	i.ticker = ticker
	i.mu.Unlock()

	for i.ctx.Err() == nil {
		select {
		case <-ticker.C:
			if i.router != nil {
				i.router.HandleInput(i.ctx, i.config.Id, math.Sin(i.t*2.0*math.Pi))
			}
			_, i.t = math.Modf(i.t + i.Dt)
		default:
			continue
		}
	}
	<-i.ctx.Done()
	i.logger.Debug("done")
	return nil
}

func (i *GenSine) Stop() {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.cancel != nil {
		defer i.cancel()
	}
	if i.ticker != nil {
		i.ticker.Stop()
	}
}
