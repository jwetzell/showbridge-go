//go:build cgo

package module_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/module"
	"github.com/stretchr/testify/require"
)

func TestBadMIDIOutput(t *testing.T) {
	tests := []struct {
		name        string
		params      map[string]any
		errorString string
	}{
		{
			name:        "no port param",
			params:      map[string]any{},
			errorString: "midi.output port error: not found",
		},
		{
			name:        "non-string port",
			params:      map[string]any{"port": 123},
			errorString: "midi.output port error: not a string",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			registration, ok := module.GetModuleRegistration("midi.output")
			require.True(t, ok)

			moduleInstance, err := registration.New(config.ModuleConfig{
				Id:     "test",
				Type:   "midi.output",
				Params: test.params,
			})

			if err != nil {
				require.EqualError(t, err, test.errorString)
				return
			}

			err = moduleInstance.Start(t.Context(), nil)

			require.Error(t, err)
			require.EqualError(t, err, test.errorString)
		})
	}
}
