package processor_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/processor"
	"github.com/jwetzell/showbridge-go/routing"
)

func TestGoodStringDecode(t *testing.T) {
	tests := []struct {
		name     string
		payload  any
		expected string
	}{
		{
			name:     "basic string",
			payload:  []byte{0x68, 0x65, 0x6c, 0x6c, 0x6f},
			expected: "hello",
		},
		{
			name:     "already string",
			payload:  "hello",
			expected: "hello",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			registration, ok := processor.GetProcessorRegistration("string.decode")
			if !ok {
				t.Fatalf("string.decode processor not registered")
			}

			processorInstance, err := registration.New(config.ProcessorConfig{
				Type: "string.decode",
			})

			if err != nil {
				t.Fatalf("string.decode failed to create processor: %s", err)
			}

			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{Payload: test.payload}, nil, nil)
			if err != nil {
				t.Fatalf("string.decode processing failed: %s", err)
			}

			gotString, ok := got.Payload.(string)
			if !ok {
				t.Fatalf("string.decode returned a %T payload: %+v", got, got)
			}

			if gotString != test.expected {
				t.Fatalf("string.decode got %+v, expected %s", got, test.expected)
			}
		})
	}
}

func TestBadStringDecode(t *testing.T) {
	stringDecoder := processor.StringDecode{}
	tests := []struct {
		name        string
		payload     any
		errorString string
	}{
		{
			name:        "non-[]byte input",
			payload:     123,
			errorString: "string.decode processor only accepts a []byte",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := EvaluateProcessFunc(&stringDecoder, t.Context(), routing.WrappedPayload{Payload: test.payload}, nil, nil)

			if err == nil {
				t.Fatalf("string.decode expected to fail but got payload: %+v", got)
			}
			if err.Error() != test.errorString {
				t.Fatalf("string.decode got error '%s', expected '%s'", err.Error(), test.errorString)
			}
		})
	}
}
