package processor_test

import (
	"testing"

	"github.com/jwetzell/morse-go"
	"github.com/jwetzell/morse-go/mopp"
	"github.com/jwetzell/showbridge-go/processor"
	"github.com/jwetzell/showbridge-go/routing"
	"github.com/stretchr/testify/require"
)

func TestGoodMOPPDecode(t *testing.T) {
	processorInstance := &processor.MOPPDecode{}
	tests := []struct {
		name     string
		payload  []byte
		expected *mopp.Packet
	}{
		{
			name:    "PARIS MOPP packet from git repo", // https://github.com/oe1wkl/Morserino-32/blob/master/Documentation/Protocol%20Description/morse_code_over_packet_protocol.md
			payload: []byte{0x5B, 0x41, 0xA4, 0x61, 0x91, 0x45, 0x70},
			expected: &mopp.Packet{
				ProtoVersion: 1,
				SerialNumber: 27,
				Speed:        16,
				States: []morse.State{
					morse.StateDit, morse.StateDah, morse.StateDah, morse.StateDit,
					morse.StateEOC,
					morse.StateDit, morse.StateDah,
					morse.StateEOC,
					morse.StateDit, morse.StateDah, morse.StateDit,
					morse.StateEOC,
					morse.StateDit, morse.StateDit,
					morse.StateEOC,
					morse.StateDit, morse.StateDit, morse.StateDit,
					morse.StateEOW,
				},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{Payload: test.payload}, nil, nil)

			if err != nil {
				t.Fatalf("mopp.decode processing failed: %s", err)
			}

			gotPacket, ok := got.Payload.(*mopp.Packet)
			if !ok {
				t.Fatalf("mopp.decode returned a %T payload: %+v", got, got)
			}

			require.Equal(t, test.expected, gotPacket)
		})
	}
}

func TestBadMOPPDecode(t *testing.T) {
	processorInstance := &processor.MOPPDecode{}
	tests := []struct {
		name        string
		payload     any
		errorString string
	}{
		{
			name:        "non []byte payload",
			payload:     123,
			errorString: "mopp.decode processor only accepts a []byte payload",
		},
		{
			name:        "empty []byte payload",
			payload:     []byte{},
			errorString: "mopp.decode processor can't work on empty []byte",
		},
		{
			name:        "not enough bytes",
			payload:     []byte{0x00},
			errorString: "mopp.decode failed to decode packet: data too short",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{Payload: test.payload}, nil, nil)

			if err == nil {
				t.Fatalf("mopp.decode expected to fail but got payload: %+v", got)
			}
			if err.Error() != test.errorString {
				t.Fatalf("mopp.decode got error '%s', expected '%s'", err.Error(), test.errorString)
			}
		})
	}
}
