package framer_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/internal/framer"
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
			name:   "basic raw framer",
			framer: framer.GetFramer("RAW"),
			input:  []byte("Hello\nWorld\nThis is a test\n"),
			expected: [][]byte{
				[]byte("Hello\nWorld\nThis is a test\n"),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			frames := test.framer.Decode(test.input)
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
			framer:   framer.GetFramer("RAW"),
			expected: []byte("Hello\nWorld\nThis is a test\n"),
			input:    []byte("Hello\nWorld\nThis is a test\n"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			frame := test.framer.Encode(test.input)
			require.Equal(t, test.expected, frame)
		})
	}
}

func TestRawFramerBuffer(t *testing.T) {
	framer := framer.GetFramer("RAW")
	framer.Decode([]byte("Hello, World!"))

	require.Equal(t, []byte{}, framer.Buffer())
	framer.Clear()
	require.Equal(t, []byte{}, framer.Buffer())
}
