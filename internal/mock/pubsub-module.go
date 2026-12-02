package mock

import (
	"context"

	"github.com/jwetzell/showbridge-go/routing"
)

func NewTestPubSubModule(id string, publishError error) *TestPubSubModule {
	return &TestPubSubModule{
		id:           id,
		publishError: publishError,
	}
}

type TestPubSubModule struct {
	id           string
	publishError error
}

func (m *TestPubSubModule) Start(ctx context.Context, router routing.Router) error {
	<-ctx.Done()
	return nil
}

func (m *TestPubSubModule) Publish(ctx context.Context, topic string, payload any) error {
	return m.publishError
}

func (m *TestPubSubModule) Stop() {}
