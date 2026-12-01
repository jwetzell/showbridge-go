package processor_test

import (
	"reflect"
	"testing"

	"github.com/jwetzell/osc-go"
	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/processor"
	"github.com/jwetzell/showbridge-go/routing"
)

func TestGoodOSCMessageDecode(t *testing.T) {
	tests := []struct {
		name     string
		payload  []byte
		expected *osc.Message
	}{
		{
			name:    "basic OSC message",
			payload: []byte{47, 116, 101, 115, 116, 0, 0, 0, 44, 0, 0, 0},
			expected: &osc.Message{
				Address: "/test",
				Args:    []osc.Arg{},
			},
		},
		{
			name:    "basic OSC message with argument",
			payload: []byte{47, 116, 101, 115, 116, 0, 0, 0, 44, 105, 0, 0, 0, 0, 0, 42},
			expected: &osc.Message{
				Address: "/test",
				Args: []osc.Arg{
					{
						Type:  'i',
						Value: int32(42),
					},
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			registration, ok := processor.GetProcessorRegistration("osc.message.decode")
			if !ok {
				t.Fatalf("osc.message.decode processor not registered")
			}

			processorInstance, err := registration.New(config.ProcessorConfig{
				Type: "osc.message.decode",
			})

			if err != nil {
				t.Fatalf("osc.message.decode failed to create processor: %s", err)
			}
			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{Payload: test.payload}, nil, nil)

			if err != nil {
				t.Fatalf("osc.message.decode processing failed: %s", err)
			}

			gotMessage, ok := got.Payload.(*osc.Message)
			if !ok {
				t.Fatalf("osc.message.decode returned a %T payload: %+v", got, got)
			}

			if !reflect.DeepEqual(gotMessage, test.expected) {
				t.Fatalf("osc.message.decode got %+v, expected %+v", gotMessage, test.expected)
			}
		})
	}
}

func TestBadOSCMessageDecode(t *testing.T) {
	processorInstance := &processor.OSCMessageDecode{}
	tests := []struct {
		name        string
		payload     any
		errorString string
	}{
		{
			name:        "non []byte payload",
			payload:     123,
			errorString: "osc.message.decode processor only accepts a []byte payload",
		},
		{
			name:        "empty []byte payload",
			payload:     []byte{},
			errorString: "osc.message.decode processor can't work on empty []byte",
		},
		{
			name:        "wrong start byte in payload",
			payload:     []byte{48, 116, 101, 115, 116, 0, 0, 0, 44, 105, 0, 0, 0, 0, 0, 42},
			errorString: "osc.message.decode processor needs an OSC looking []byte",
		},
		{
			name:        "invalid OSC payload",
			payload:     []byte{47, 116, 101, 115, 116, 0},
			errorString: "osc.message.decode processor failed to decode OSC message: OSC string is not properly padded",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{Payload: test.payload}, nil, nil)

			if err == nil {
				t.Fatalf("osc.message.decode expected to fail but got payload: %+v", got)
			}
			if err.Error() != test.errorString {
				t.Fatalf("osc.message.decode got error '%s', expected '%s'", err.Error(), test.errorString)
			}
		})
	}
}
