package processor

import (
	"context"
	"fmt"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/routing"
)

func init() {
	RegisterProcessor(ProcessorRegistration{
		Type:        "time.sleep",
		Title:       "Sleep",
		Description: "Sleeps for the specified duration",
		ParamsSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"duration": {
					Title:       "Duration",
					Description: "time to sleep for",
					Type:        "string",
				},
			},
			Required:             []string{"duration"},
			AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		},
		New: func(config config.ProcessorConfig) (routing.Processor, error) {
			processorParams := config.Params

			durationStr, err := processorParams.GetString("duration")
			if err != nil {
				return nil, fmt.Errorf("time.sleep duration error: %w", err)
			}
			duration, err := time.ParseDuration(durationStr)
			if err != nil {
				return nil, fmt.Errorf("time.sleep duration error: %w", err)
			}

			return &TimeSleep{config: config, Duration: duration}, nil
		},
	})
}

type TimeSleep struct {
	config   config.ProcessorConfig
	Duration time.Duration
}

func (ts *TimeSleep) Process(next routing.ProcessFunc) routing.ProcessFunc {
	return func(ctx context.Context, wrappedPayload routing.WrappedPayload, moduleManager routing.ModuleManager, router routing.Router) (routing.WrappedPayload, error) {
		time.Sleep(ts.Duration)
		return next(ctx, wrappedPayload, moduleManager, router)
	}
}
