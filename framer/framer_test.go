package framer_test

import (
	"bytes"
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/framer"
	"github.com/stretchr/testify/require"
)

func TestNilGetFramer(t *testing.T) {
	_, ok := framer.GetFramerRegistration("asdfasdf")
	require.False(t, ok)
}

func TestFramedWriter(t *testing.T) {
	writer := bytes.Buffer{}
	rawFramerRegistration, ok := framer.GetFramerRegistration("raw")
	require.True(t, ok)
	framerInstance, err := rawFramerRegistration.New(config.FramerConfig{})
	require.NoError(t, err)
	framedWriter := framer.NewFramedWriter(&writer, framerInstance)
	framedWriter.Write([]byte("test"))
	require.Equal(t, []byte("test"), writer.Bytes())
}
