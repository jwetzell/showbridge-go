package showbridge_test

import (
	"context"
	"log/slog"
	"sync"
	"testing"

	"github.com/jwetzell/showbridge-go"
	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/module"
	"github.com/jwetzell/showbridge-go/routing"
	"github.com/stretchr/testify/require"
)

func init() {
	module.RegisterModule(module.ModuleRegistration{
		Type: "mock.counter",
		New: func(config config.ModuleConfig) (routing.Module, error) {
			return &MockCounterModule{config: config, logger: slog.Default()}, nil
		},
	})
}

type MockCounterModule struct {
	config      config.ModuleConfig
	ctx         context.Context
	outputCount int
	mu          sync.Mutex
	router      routing.Router
	logger      *slog.Logger
	cancel      context.CancelFunc
}

func (mcm *MockCounterModule) Output(context.Context, any) error {
	mcm.mu.Lock()
	defer mcm.mu.Unlock()
	mcm.outputCount += 1
	return nil
}

func (mcm *MockCounterModule) Start(ctx context.Context, router routing.Router) error {
	mcm.mu.Lock()
	mcm.router = router
	moduleContext, cancel := context.WithCancel(ctx)
	mcm.ctx = moduleContext
	mcm.cancel = cancel
	mcm.mu.Unlock()
	<-mcm.ctx.Done()
	return nil
}

func (mcm *MockCounterModule) Stop() {
	mcm.mu.Lock()
	if mcm.cancel != nil {
		mcm.cancel()
	}
	mcm.mu.Unlock()
}

func TestNewRouter(t *testing.T) {
	routerConfig := config.Config{
		Modules: []config.ModuleConfig{
			{
				Id:   "mock",
				Type: "mock.counter",
			},
		},
		Routes: []config.RouteConfig{},
	}

	router, moduleErrors, routeErrors := showbridge.NewRouter(routerConfig)

	require.Nil(t, moduleErrors)
	require.Nil(t, routeErrors)
	require.Equal(t, routerConfig, router.GetRunningConfig())
}

func TestNewRouterNoModuleId(t *testing.T) {
	routerConfig := config.Config{
		Modules: []config.ModuleConfig{
			{
				Id:   "",
				Type: "mock.counter",
			},
		},
	}

	_, moduleErrors, _ := showbridge.NewRouter(routerConfig)

	require.NotNil(t, moduleErrors)
}

func TestNewRouterUnknownModuleType(t *testing.T) {
	routerConfig := config.Config{
		Modules: []config.ModuleConfig{
			{
				Id:   "mock",
				Type: "asd.fjlkj23oiu4ksldj",
			},
		},
	}

	_, moduleErrors, _ := showbridge.NewRouter(routerConfig)

	require.NotNil(t, moduleErrors)
}

func TestNewRouterDuplicateModuleId(t *testing.T) {
	routerConfig := config.Config{
		Modules: []config.ModuleConfig{
			{
				Id:   "mock",
				Type: "mock.counter",
			},
			{
				Id:   "mock",
				Type: "mock.counter",
			},
		},
	}

	_, moduleErrors, _ := showbridge.NewRouter(routerConfig)

	require.NotNil(t, moduleErrors)
	require.Len(t, moduleErrors, 1)

	require.Equal(t, "module id already exists", moduleErrors[0].Error)
}

func TestNewRouterRouteWithUnknwonProcessor(t *testing.T) {
	routerConfig := config.Config{
		Modules: []config.ModuleConfig{
			{
				Id:   "mock",
				Type: "mock.counter",
			},
		},
		Routes: []config.RouteConfig{
			{
				Input: "mock",
				Processors: []config.ProcessorConfig{
					{
						Type: "asdfasdf",
					},
				},
			},
		},
	}

	_, _, routeErrors := showbridge.NewRouter(routerConfig)

	require.NotNil(t, routeErrors)

	require.Len(t, routeErrors, 1)

	require.Equal(t, "problem loading processor registration for processor type: asdfasdf", routeErrors[0].Error)
}
