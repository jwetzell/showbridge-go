package mock

import (
	"context"

	"github.com/jwetzell/showbridge-go/routing"
)

func NewTestModule(id string) *TestModule {
	return &TestModule{
		id: id,
	}
}

type TestModule struct {
	id string
}

func (m *TestModule) Start(ctx context.Context, router routing.Router) error {
	<-ctx.Done()
	return nil
}

func (m *TestModule) Stop() {}
