package processor_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/processor"
	"github.com/jwetzell/showbridge-go/routing"
)

type testModuleManager map[string]routing.Module

func (m testModuleManager) GetModule(name string) (routing.Module, bool) {
	mod, ok := m[name]
	return mod, ok
}

func (m testModuleManager) Get(ctx context.Context, store string, name string) (any, error) {
	module, ok := m.GetModule(name)
	if !ok {
		return nil, fmt.Errorf("module not found: %s", name)
	}

	kvModule, ok := module.(routing.KeyValueModule)
	if !ok {
		return nil, fmt.Errorf("module is not a KeyValueModule: %s", name)
	}
	return kvModule, nil
}

func (m testModuleManager) Set(ctx context.Context, store string, name string, value any) error {
	module, ok := m.GetModule(name)
	if !ok {
		return fmt.Errorf("module not found: %s", name)
	}

	kvModule, ok := module.(routing.KeyValueModule)
	if !ok {
		return fmt.Errorf("module is not a KeyValueModule: %s", name)
	}

	return kvModule.Set(ctx, store, value)
}

type TestProcessor struct {
	Config config.ProcessorConfig
}

func (p *TestProcessor) Process(next routing.ProcessFunc) routing.ProcessFunc {
	return func(ctx context.Context, wrappedPayload routing.WrappedPayload, moduleManager routing.ModuleManager, router routing.Router) (routing.WrappedPayload, error) {
		// NOTE(jwetzell): NOP
		return next(ctx, wrappedPayload, moduleManager, router)
	}
}

type TestStruct struct {
	String   string
	Int      int
	Float    float64
	Bool     bool
	Data     any
	IntSlice []int
}

func (t TestStruct) GetString() string {
	return t.String
}

func (t TestStruct) GetInt() int {
	return t.Int
}

func (t TestStruct) GetFloat() float64 {
	return t.Float
}

func (t TestStruct) GetBool() bool {
	return t.Bool
}

func (t TestStruct) GetData() any {
	return t.Data
}

func (t TestStruct) GetIntSlice() []int {
	return t.IntSlice
}

func (t TestStruct) Void() {}

func (t TestStruct) MultipleReturnValues() (string, int) {
	return t.String, t.Int
}

type TestRouter struct {
	handler func(ctx context.Context, sourceId string, payload any) (bool, []routing.RouteIOError)
}

func (r *TestRouter) HandleInput(ctx context.Context, sourceId string, payload any) (bool, []routing.RouteIOError) {
	return r.handler(ctx, sourceId, payload)
}

func NewTestRouter(handler func(ctx context.Context, sourceId string, payload any) (bool, []routing.RouteIOError)) *TestRouter {
	return &TestRouter{
		handler: handler,
	}
}

func TestProcessorBadRegistrationNoType(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("processor registration should have panicked but did not")
		}
	}()

	processor.RegisterProcessor(processor.ProcessorRegistration{
		Type: "",
		New: func(config config.ProcessorConfig) (routing.Processor, error) {
			return &TestProcessor{}, nil
		},
	})
}

func TestProcessorBadRegistrationNoNew(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("processor registration should have panicked but did not")
		}
	}()

	processor.RegisterProcessor(processor.ProcessorRegistration{
		Type: "test",
		New:  nil,
	})
}

func TestProcessorBadRegistrationExistingType(t *testing.T) {
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("processor registration should have panicked but did not")
		}
	}()

	processor.RegisterProcessor(processor.ProcessorRegistration{
		Type: "string.create",
		New: func(config config.ProcessorConfig) (routing.Processor, error) {
			return &TestProcessor{}, nil
		},
	})
}

func EvaluateProcessFunc(processor routing.Processor, ctx context.Context, wrappedPayload routing.WrappedPayload, moduleManager routing.ModuleManager, router routing.Router) (routing.WrappedPayload, error) {

	pf := processor.Process(func(ctx context.Context, wp routing.WrappedPayload, mm routing.ModuleManager, r routing.Router) (routing.WrappedPayload, error) {
		return wp, nil
	})

	return pf(ctx, wrappedPayload, moduleManager, router)
}
