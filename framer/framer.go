package framer

import (
	"fmt"
	"io"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/jwetzell/showbridge-go/config"
)

type Framer interface {
	Decode([]byte) [][]byte
	Encode([]byte) []byte
	Clear()
	Buffer() []byte
}

type FramerRegistration struct {
	Type         string             `json:"type"`
	Title        string             `json:"title,omitempty"`
	Description  string             `json:"description,omitempty"`
	ParamsSchema *jsonschema.Schema `json:"paramsSchema,omitempty"`
	New          func(config.FramerConfig) (Framer, error)
}

func RegisterFramer(framer FramerRegistration) {

	if framer.Type == "" {
		panic("framer type is missing")
	}
	if framer.New == nil {
		panic("missing FramerRegistration.New")
	}

	framerRegistryMu.Lock()
	defer framerRegistryMu.Unlock()

	_, exists := framerRegistry[string(framer.Type)]
	if exists {
		panic(fmt.Sprintf("framer already registered: %s", framer.Type))
	}
	framerRegistry[string(framer.Type)] = framer
}

type FramerRegistry map[string]FramerRegistration

func GetFramerRegistration(framerType string) (FramerRegistration, bool) {
	framerRegistryMu.RLock()
	defer framerRegistryMu.RUnlock()
	framer, ok := framerRegistry[framerType]
	return framer, ok
}

func GetFramerRegistrations() []FramerRegistration {
	framerRegistryMu.RLock()
	defer framerRegistryMu.RUnlock()

	registrations := make([]FramerRegistration, 0, len(framerRegistry))
	for _, framer := range framerRegistry {
		registrations = append(registrations, framer)
	}
	return registrations
}

var (
	framerRegistryMu sync.RWMutex
	framerRegistry   = make(map[string]FramerRegistration)
)

type FramedWriter struct {
	writer io.Writer
	framer Framer
}

func NewFramedWriter(writer io.Writer, framer Framer) *FramedWriter {
	return &FramedWriter{
		writer: writer,
		framer: framer,
	}
}

func (fw *FramedWriter) Write(data []byte) (int, error) {
	encoded := fw.framer.Encode(data)
	return fw.writer.Write(encoded)
}

func AnyToFramerConfig(framerConfigRaw any) (config.FramerConfig, error) {
	framerConfigMap, ok := framerConfigRaw.(map[string]any)
	if !ok {
		return config.FramerConfig{}, fmt.Errorf("not a map")
	}

	framerType, ok := framerConfigMap["type"]
	if !ok {
		return config.FramerConfig{}, fmt.Errorf("type error: not found")
	}
	framerTypeStr, ok := framerType.(string)
	if !ok {
		return config.FramerConfig{}, fmt.Errorf("type error: not a string")
	}

	framerParams, ok := framerConfigMap["params"]

	if !ok {
		return config.FramerConfig{
			Type:   framerTypeStr,
			Params: nil,
		}, nil
	}

	framerParamsMap, ok := framerParams.(map[string]any)
	if !ok {
		return config.FramerConfig{}, fmt.Errorf("params error: not a map")
	}

	return config.FramerConfig{
		Type:   framerTypeStr,
		Params: framerParamsMap,
	}, nil
}
