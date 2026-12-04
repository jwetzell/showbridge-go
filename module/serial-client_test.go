//go:build cgo

package module_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/module"
)

func TestBadSerialClient(t *testing.T) {
	tests := []struct {
		name        string
		params      map[string]any
		errorString string
	}{
		{
			name: "no port param",
			params: map[string]any{
				"framer": map[string]any{
					"type": "raw",
				},
			},
			errorString: "serial.client port error: not found",
		},
		{
			name: "non-string port param",
			params: map[string]any{
				"port": 8000,
				"framer": map[string]any{
					"type": "raw",
				},
			},
			errorString: "serial.client port error: not a string",
		},
		{
			name: "no framer param",
			params: map[string]any{
				"port": "/dev/ttyUSB0",
			},
			errorString: "serial.client framer config not found",
		},
		{
			name: "invalid framer param",
			params: map[string]any{
				"port":   "/dev/ttyUSB0",
				"framer": 1,
			},
			errorString: "serial.client framer config invalid: not a map",
		},
		{
			name: "unknown framer type",
			params: map[string]any{
				"port": "/dev/ttyUSB0",
				"framer": map[string]any{
					"type": "asdfasdfasdfasdflkj",
				},
			},
			errorString: "serial.client unknown framer type: asdfasdfasdfasdflkj",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			registration, ok := module.GetModuleRegistration("serial.client")
			if !ok {
				t.Fatalf("serial.client module not registered")
			}

			moduleInstance, err := registration.New(config.ModuleConfig{
				Id:     "test",
				Type:   "serial.client",
				Params: test.params,
			})

			if err != nil {
				if test.errorString != err.Error() {
					t.Fatalf("serial.client got error '%s', expected '%s'", err.Error(), test.errorString)
				}
				return
			}

			err = moduleInstance.Start(t.Context(), nil)

			if err == nil {
				t.Fatalf("serial.client expected to fail")
			}

			if err.Error() != test.errorString {
				t.Fatalf("serial.client got error '%s', expected '%s'", err.Error(), test.errorString)
			}
		})
	}
}
