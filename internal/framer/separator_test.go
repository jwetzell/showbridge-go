package framer_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/internal/framer"
	"github.com/stretchr/testify/require"
)

func TestGoodSeparatorFramerDecode(t *testing.T) {
	tests := []struct {
		name     string
		framer   framer.Framer
		input    []byte
		expected [][]byte
		buffer   []byte
	}{
		{
			name:   "new line separator",
			framer: framer.GetFramer("LF"),
			input:  []byte("Hello\nWorld\nThis is a test\n"),
			expected: [][]byte{
				[]byte("Hello"),
				[]byte("World"),
				[]byte("This is a test"),
			},
			buffer: []byte{},
		},
		{
			name:   "CR separator",
			framer: framer.GetFramer("CR"),
			input:  []byte("Hello\rWorld\rThis is a test\r"),
			expected: [][]byte{
				[]byte("Hello"),
				[]byte("World"),
				[]byte("This is a test"),
			},
			buffer: []byte{},
		},
		{
			name:   "CRLF separator",
			framer: framer.GetFramer("CRLF"),
			input:  []byte("Hello\r\nWorld\r\nThis is a test\r\n"),
			expected: [][]byte{
				[]byte("Hello"),
				[]byte("World"),
				[]byte("This is a test"),
			},
			buffer: []byte{},
		},
		{
			name:   "extra data after separator",
			framer: framer.GetFramer("CRLF"),
			input:  []byte("Hello\r\nWorld\r\nThis is a test\r\nextra"),
			expected: [][]byte{
				[]byte("Hello"),
				[]byte("World"),
				[]byte("This is a test"),
			},
			buffer: []byte("extra"),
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

func TestGoodSeparatorFramerEncode(t *testing.T) {
	tests := []struct {
		name     string
		framer   framer.Framer
		input    []byte
		expected []byte
	}{
		{
			name:     "new line separator",
			framer:   framer.GetFramer("LF"),
			input:    []byte("Hello"),
			expected: []byte("Hello\n"),
		},
		{
			name:     "CR separator",
			framer:   framer.GetFramer("CR"),
			input:    []byte("Hello"),
			expected: []byte("Hello\r"),
		},
		{
			name:     "CRLF separator",
			framer:   framer.GetFramer("CRLF"),
			input:    []byte("Hello"),
			expected: []byte("Hello\r\n"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			frame := test.framer.Encode(test.input)
			require.Equal(t, test.expected, frame)
		})
	}
}

func TestSeparatorFrameBuffer(t *testing.T) {
	framer := framer.GetFramer("LF")
	framer.Decode([]byte("Hello\nWorld\nThis is a test\nextra"))
	require.Equal(t, []byte("extra"), framer.Buffer())
	framer.Clear()
	require.Equal(t, []byte{}, framer.Buffer())
}
