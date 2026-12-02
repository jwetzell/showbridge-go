package mock

import (
	"context"

	"github.com/jwetzell/showbridge-go/routing"
	"gitlab.com/gomidi/midi/v2"
)

type TestMIDIOutputModule struct {
	outputFunc func(ctx context.Context, msg midi.Message) error
}

func (m *TestMIDIOutputModule) Start(ctx context.Context, router routing.Router) error {
	<-ctx.Done()
	return nil
}

func (m *TestMIDIOutputModule) Stop() {}

func (m *TestMIDIOutputModule) Output(ctx context.Context, msg midi.Message) error {
	if m.outputFunc != nil {
		return m.outputFunc(ctx, msg)
	}
	return nil
}

func NewTestMIDIOutputModule(outputFunc func(ctx context.Context, msg midi.Message) error) *TestMIDIOutputModule {
	return &TestMIDIOutputModule{
		outputFunc: outputFunc,
	}
}
