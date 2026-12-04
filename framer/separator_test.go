package framer_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/framer"
	"github.com/stretchr/testify/require"
)

func TestGoodSeparatorFramerDecode(t *testing.T) {
	tests := []struct {
		name     string
		params   map[string]interface{}
		input    []byte
		expected [][]byte
		buffer   []byte
	}{
		{
			name:   "new line separator",
			params: map[string]interface{}{"separator": "\n"},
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
			params: map[string]interface{}{"separator": "\r"},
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
			params: map[string]interface{}{"separator": "\r\n"},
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
			params: map[string]interface{}{"separator": "\r\n"},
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
			framerRegistration, ok := framer.GetFramerRegistration("separator")
			require.True(t, ok)
			framerInstance, err := framerRegistration.New(config.FramerConfig{Params: test.params})
			require.NoError(t, err)
			frames := framerInstance.Decode(test.input)
			require.Equal(t, test.expected, frames)
			require.Equal(t, test.buffer, framerInstance.Buffer())
		})
	}
}

func TestGoodSeparatorFramerEncode(t *testing.T) {
	tests := []struct {
		name     string
		params   map[string]interface{}
		input    []byte
		expected []byte
	}{
		{
			name:     "new line separator",
			params:   map[string]interface{}{"separator": "\n"},
			input:    []byte("Hello"),
			expected: []byte("Hello\n"),
		},
		{
			name:     "CR separator",
			params:   map[string]interface{}{"separator": "\r"},
			input:    []byte("Hello"),
			expected: []byte("Hello\r"),
		},
		{
			name:     "CRLF separator",
			params:   map[string]interface{}{"separator": "\r\n"},
			input:    []byte("Hello"),
			expected: []byte("Hello\r\n"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			framerRegistration, ok := framer.GetFramerRegistration("separator")
			require.True(t, ok)
			framerInstance, err := framerRegistration.New(config.FramerConfig{Params: test.params})
			require.NoError(t, err)
			frame := framerInstance.Encode(test.input)
			require.Equal(t, test.expected, frame)
		})
	}
}

func TestSeparatorFrameBuffer(t *testing.T) {
	framerRegistration, ok := framer.GetFramerRegistration("separator")
	require.True(t, ok)
	framerInstance, err := framerRegistration.New(config.FramerConfig{Params: map[string]interface{}{"separator": "\n"}})
	require.NoError(t, err)
	framerInstance.Decode([]byte("Hello\nWorld\nThis is a test\nextra"))
	require.Equal(t, []byte("extra"), framerInstance.Buffer())
	framerInstance.Clear()
	require.Equal(t, []byte{}, framerInstance.Buffer())
}
