package processor_test

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/processor"
	"github.com/jwetzell/showbridge-go/routing"
	"github.com/stretchr/testify/require"
)

func TestGoodTimeSleep(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		payload  any
	}{
		{
			name:     "string payload",
			payload:  "hello",
			duration: 10 * time.Second,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registration, ok := processor.GetProcessorRegistration("time.sleep")
			require.True(t, ok)

			processorInstance, err := registration.New(config.ProcessorConfig{
				Type:   "time.sleep",
				Params: map[string]any{"duration": test.duration.String()},
			})

			require.NoError(t, err)
			called := false
			processFunc := processorInstance.Process(func(ctx context.Context, wp routing.WrappedPayload, mm routing.ModuleManager, r routing.Router) (routing.WrappedPayload, error) {
				called = true
				return wp, nil
			})

			synctest.Test(t, func(t *testing.T) {
				startTime := time.Now()
				got, err := processFunc(t.Context(), routing.WrappedPayload{Payload: test.payload}, nil, nil)

				require.NoError(t, err)
				require.True(t, called)
				require.GreaterOrEqual(t, time.Since(startTime).Milliseconds(), test.duration.Milliseconds())
				require.Equal(t, test.payload, got.Payload)
			})

		})
	}
}

func TestBadTimeSleep(t *testing.T) {
	tests := []struct {
		name        string
		params      map[string]any
		payload     any
		errorString string
	}{
		{
			name:        "no-duration param",
			payload:     "hello",
			params:      map[string]any{},
			errorString: "time.sleep duration error: not found",
		},
		{
			name:    "non-string duration param",
			payload: "hello",
			params: map[string]any{
				"duration": 1000,
			},
			errorString: "time.sleep duration error: not a string",
		},
		{
			name:        "invalid duration format",
			payload:     "hello",
			params:      map[string]any{"duration": "invalid"},
			errorString: "time.sleep duration error: time: invalid duration \"invalid\"",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registration, ok := processor.GetProcessorRegistration("time.sleep")
			require.True(t, ok)

			processorInstance, err := registration.New(config.ProcessorConfig{
				Type:   "time.sleep",
				Params: test.params,
			})

			if err != nil {
				require.EqualError(t, err, test.errorString)
				return
			}

			synctest.Test(t, func(t *testing.T) {
				_, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{Payload: test.payload}, nil, nil)

				require.Error(t, err)
				require.EqualError(t, err, test.errorString)
			})
		})
	}
}
