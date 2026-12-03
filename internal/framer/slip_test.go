package framer_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/internal/framer"
	"github.com/stretchr/testify/require"
)

func TestGoodSLIPFramerDecode(t *testing.T) {
	tests := []struct {
		name     string
		framer   framer.Framer
		input    []byte
		expected [][]byte
		buffer   []byte
	}{
		{
			name:   "OSC SLIP messages",
			framer: framer.GetFramer("SLIP"),
			input:  []byte{0xc0, 0x2f, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00, 0xc0},
			expected: [][]byte{
				{0x2f, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00},
			},
			buffer: []byte{},
		},
		{
			name:     "SLIP decode escaped end",
			framer:   framer.GetFramer("SLIP"),
			expected: [][]byte{{0xc0}},
			input:    []byte{0xc0, 0xdb, 0xdc, 0xc0},
			buffer:   []byte{},
		},
		{
			name:     "SLIP decode escaped escape",
			framer:   framer.GetFramer("SLIP"),
			expected: [][]byte{{0xdb}},
			input:    []byte{0xc0, 0xdb, 0xdd, 0xc0},
			buffer:   []byte{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			frames := test.framer.Decode(test.input)
			require.Equal(t, test.expected, frames)
			require.Equal(t, test.buffer, test.framer.Buffer())
		})
	}
}

func TestGoodSLIPFramerEncode(t *testing.T) {
	tests := []struct {
		name     string
		framer   framer.Framer
		input    []byte
		expected []byte
	}{
		{
			name:   "OSC SLIP messages",
			framer: framer.GetFramer("SLIP"),
			input: []byte{
				0x2f, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00,
			},
			expected: []byte{0xc0, 0x2f, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00, 0xc0},
		},
		{
			name:     "SLIP encode end",
			framer:   framer.GetFramer("SLIP"),
			input:    []byte{0xc0},
			expected: []byte{0xc0, 0xdb, 0xdc, 0xc0},
		},
		{
			name:     "SLIP encode esc",
			framer:   framer.GetFramer("SLIP"),
			input:    []byte{0xdb},
			expected: []byte{0xc0, 0xdb, 0xdd, 0xc0},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			frame := test.framer.Encode(test.input)
			require.Equal(t, test.expected, frame)
		})
	}
}

func TestSlipFramerBuffer(t *testing.T) {
	framer := framer.GetFramer("SLIP")
	framer.Decode([]byte{0xc0, 0x2f, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00, 0xc0, 0xc0, 0x45})
	require.Equal(t, []byte{0x45}, framer.Buffer())
	framer.Clear()
	require.Equal(t, []byte{}, framer.Buffer())
}
