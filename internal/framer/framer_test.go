package framer_test

import (
	"bytes"
	"testing"

	"github.com/jwetzell/showbridge-go/internal/framer"
	"github.com/stretchr/testify/require"
)

func TestNilGetFramer(t *testing.T) {
	nilFramer := framer.GetFramer("asldfiudchuehrkbjbkjrbb")
	require.Nil(t, nilFramer)
}

func TestFramedWriter(t *testing.T) {
	writer := bytes.Buffer{}
	framedWriter := framer.NewFramedWrite(&writer, framer.GetFramer("RAW"))
	framedWriter.Write([]byte("test"))
	require.Equal(t, []byte("test"), writer.Bytes())
}
