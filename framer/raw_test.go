package framer_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/framer"
	"github.com/stretchr/testify/require"
)

func TestGoodRawFramerDecode(t *testing.T) {
	tests := []struct {
		name     string
		framer   framer.Framer
		input    []byte
		expected [][]byte
	}{
		{
			name:  "basic raw framer",
			input: []byte("Hello\nWorld\nThis is a test\n"),
			expected: [][]byte{
				[]byte("Hello\nWorld\nThis is a test\n"),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			framerRegistration, ok := framer.GetFramerRegistration("raw")
			require.True(t, ok)
			framerInstance, err := framerRegistration.New(config.FramerConfig{})
			require.NoError(t, err)
			frames := framerInstance.Decode(test.input)
			require.Equal(t, test.expected, frames)
		})
	}
}

func TestGoodRawFramerEncode(t *testing.T) {
	tests := []struct {
		name     string
		framer   framer.Framer
		expected []byte
		input    []byte
	}{
		{
			name:     "basic raw framer",
			expected: []byte("Hello\nWorld\nThis is a test\n"),
			input:    []byte("Hello\nWorld\nThis is a test\n"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			framerRegistration, ok := framer.GetFramerRegistration("raw")
			require.True(t, ok)
			framerInstance, err := framerRegistration.New(config.FramerConfig{})
			require.NoError(t, err)
			frame := framerInstance.Encode(test.input)
			require.Equal(t, test.expected, frame)
		})
	}
}

func TestRawFramerBuffer(t *testing.T) {
	framerRegistration, ok := framer.GetFramerRegistration("raw")
	require.True(t, ok)
	framerInstance, err := framerRegistration.New(config.FramerConfig{})
	require.NoError(t, err)
	framerInstance.Decode([]byte("Hello, World!"))

	require.Equal(t, []byte{}, framerInstance.Buffer())
	framerInstance.Clear()
	require.Equal(t, []byte{}, framerInstance.Buffer())
}
