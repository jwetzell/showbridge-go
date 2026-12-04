package framer

import (
	"bytes"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/config"
)

func init() {
	RegisterFramer(FramerRegistration{
		Type:        "separator",
		Description: "Splits incoming data based on a specified sequence of characters",
		ParamsSchema: &jsonschema.Schema{
			Type: "object",
			Properties: map[string]*jsonschema.Schema{
				"separator": {
					Title:       "Separator",
					Description: "sequence used to separate messages",
					Type:        "string",
				},
			},
			Required:             []string{"separator"},
			AdditionalProperties: &jsonschema.Schema{Not: &jsonschema.Schema{}},
		},
		New: func(config config.FramerConfig) (Framer, error) {
			separatorString, err := config.Params.GetString("separator")
			if err != nil {
				return nil, fmt.Errorf("separator error: %w", err)
			}
			return newByteSeparatorFramer([]byte(separatorString)), nil
		},
	})
}

type byteSeparatorFramer struct {
	buffer    []byte
	separator []byte
}

func newByteSeparatorFramer(separator []byte) *byteSeparatorFramer {
	return &byteSeparatorFramer{separator: separator, buffer: []byte{}}
}

func (bsf *byteSeparatorFramer) Decode(data []byte) [][]byte {
	messages := [][]byte{}

	bsf.buffer = append(bsf.buffer, data...)

	parts := bytes.Split(bsf.buffer, bsf.separator)

	if len(parts) > 0 {
		bsf.buffer = parts[len(parts)-1]
		messages = parts[:len(parts)-1]
	}

	return messages
}

func (bsf *byteSeparatorFramer) Encode(data []byte) []byte {
	return append(data, bsf.separator...)
}

func (bsf *byteSeparatorFramer) Clear() {
	bsf.buffer = []byte{}
}

func (bsf *byteSeparatorFramer) Buffer() []byte {
	return bsf.buffer
}
