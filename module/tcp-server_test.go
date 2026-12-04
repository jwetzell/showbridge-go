package module_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/module"
)

// TODO(jwetzell): figure out how to test this
func TestGoodTCPServer(t *testing.T) {

	testCases := []struct {
		name   string
		params map[string]any
	}{
		{
			name: "minimal config",
			params: map[string]any{
				"port": 8000,
				"framer": map[string]any{
					"type": "raw",
				},
			},
		},
	}

	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {

			registration, ok := module.GetModuleRegistration("net.tcp.server")
			if !ok {
				t.Fatalf("net.tcp.server module not registered")
			}

			_, err := registration.New(config.ModuleConfig{
				Id:     "test",
				Type:   "net.tcp.server",
				Params: test.params,
			})

			if err != nil {
				t.Fatalf("net.tcp.server failed to create module: %s", err)
			}
		})
	}
}

func TestBadTCPServer(t *testing.T) {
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
			errorString: "net.tcp.server port error: not found",
		},
		{
			name: "non-number port param",
			params: map[string]any{
				"port": "8000",
				"framer": map[string]any{
					"type": "raw",
				},
			},
			errorString: "net.tcp.server port error: not a number",
		},
		{
			name: "no framer config",
			params: map[string]any{
				"port": 8000,
			},
			errorString: "net.tcp.server framer config not found",
		},
		{
			name: "invalid framer config",
			params: map[string]any{
				"port":   8000,
				"framer": 1,
			},
			errorString: "net.tcp.server framer config invalid: not a map",
		},
		{
			name: "unknown framer type",
			params: map[string]any{
				"port": 8000,
				"framer": map[string]any{
					"type": "asdfasdf",
				},
			},
			errorString: "net.tcp.server unknown framer type: asdfasdf",
		},
		{
			name: "non-string ip param",
			params: map[string]any{
				"port": 8000,
				"framer": map[string]any{
					"type": "raw",
				},
				"ip": 123,
			},
			errorString: "net.tcp.server ip error: not a string",
		},
		{
			name: "invalid addr",
			params: map[string]any{
				"ip":   "127.0.0.",
				"port": 8000,
				"framer": map[string]any{
					"type": "raw",
				},
			},
			errorString: "lookup 127.0.0.: no such host",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			registration, ok := module.GetModuleRegistration("net.tcp.server")
			if !ok {
				t.Fatalf("net.tcp.server module not registered")
			}

			moduleInstance, err := registration.New(config.ModuleConfig{
				Id:     "test",
				Type:   "net.tcp.server",
				Params: test.params,
			})

			if err != nil {
				if test.errorString != err.Error() {
					t.Fatalf("net.tcp.server got error '%s', expected '%s'", err.Error(), test.errorString)
				}
				return
			}

			err = moduleInstance.Start(t.Context(), nil)

			if err == nil {
				t.Fatalf("net.tcp.server expected to fail")
			}

			if err.Error() != test.errorString {
				t.Fatalf("net.tcp.server got error '%s', expected '%s'", err.Error(), test.errorString)
			}
		})
	}
}
