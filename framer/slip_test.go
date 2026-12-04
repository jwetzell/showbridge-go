package framer_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/framer"
	"github.com/stretchr/testify/require"
)

func TestGoodSLIPFramerDecode(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected [][]byte
		buffer   []byte
	}{
		{
			name:  "OSC SLIP messages",
			input: []byte{0xc0, 0x2f, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00, 0xc0},
			expected: [][]byte{
				{0x2f, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00},
			},
			buffer: []byte{},
		},
		{
			name:     "SLIP decode escaped end",
			expected: [][]byte{{0xc0}},
			input:    []byte{0xc0, 0xdb, 0xdc, 0xc0},
			buffer:   []byte{},
		},
		{
			name:     "SLIP decode escaped escape",
			expected: [][]byte{{0xdb}},
			input:    []byte{0xc0, 0xdb, 0xdd, 0xc0},
			buffer:   []byte{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			framerRegistration, ok := framer.GetFramerRegistration("slip")
			require.True(t, ok)
			framerInstance, err := framerRegistration.New(config.FramerConfig{})
			require.NoError(t, err)

			frames := framerInstance.Decode(test.input)
			require.Equal(t, test.expected, frames)
			require.Equal(t, test.buffer, framerInstance.Buffer())
		})
	}
}

func TestGoodSLIPFramerEncode(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected []byte
	}{
		{
			name: "OSC SLIP messages",
			input: []byte{
				0x2f, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00,
			},
			expected: []byte{0xc0, 0x2f, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00, 0xc0},
		},
		{
			name:     "SLIP encode end",
			input:    []byte{0xc0},
			expected: []byte{0xc0, 0xdb, 0xdc, 0xc0},
		},
		{
			name:     "SLIP encode esc",
			input:    []byte{0xdb},
			expected: []byte{0xc0, 0xdb, 0xdd, 0xc0},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			framerRegistration, ok := framer.GetFramerRegistration("slip")
			require.True(t, ok)
			framerInstance, err := framerRegistration.New(config.FramerConfig{})
			require.NoError(t, err)

			frame := framerInstance.Encode(test.input)
			require.Equal(t, test.expected, frame)
		})
	}
}

func TestSlipFramerBuffer(t *testing.T) {
	framerRegistration, ok := framer.GetFramerRegistration("slip")
	require.True(t, ok)
	framerInstance, err := framerRegistration.New(config.FramerConfig{})
	require.NoError(t, err)
	framerInstance.Decode([]byte{0xc0, 0x2f, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x00, 0x00, 0x2c, 0x00, 0x00, 0x00, 0xc0, 0xc0, 0x45})
	require.Equal(t, []byte{0x45}, framerInstance.Buffer())
	framerInstance.Clear()
	require.Equal(t, []byte{}, framerInstance.Buffer())
}
