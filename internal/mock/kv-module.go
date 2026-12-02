package mock

import (
	"context"

	"github.com/jwetzell/showbridge-go/routing"
)

func NewTestKVModule(id string, presetValues map[string]any, getError error, setError error) *TestKVModule {
	return &TestKVModule{
		id:       id,
		kvData:   presetValues,
		getError: getError,
		setError: setError,
	}
}

type TestKVModule struct {
	id       string
	kvData   map[string]any
	getError error
	setError error
}

func (m *TestKVModule) Start(ctx context.Context, router routing.Router) error {
	<-ctx.Done()
	return nil
}

func (m *TestKVModule) Stop() {}

func (m *TestKVModule) Get(ctx context.Context, key string) (any, error) {
	if m.getError != nil {
		return nil, m.getError
	}
	if m.kvData == nil {
		return nil, nil
	}
	value, ok := m.kvData[key]
	if !ok {
		return nil, nil
	}
	return value, nil
}

func (m *TestKVModule) Set(ctx context.Context, key string, value any) error {
	if m.setError != nil {
		return m.setError
	}
	if m.kvData == nil {
		m.kvData = make(map[string]any)
	}
	m.kvData[key] = value
	return nil
}
