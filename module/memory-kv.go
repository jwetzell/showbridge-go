//go:build cgo

package module

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/routing"

	_ "github.com/mattn/go-sqlite3"
)

func init() {
	RegisterModule(ModuleRegistration{
		Type:        "memory.kv",
		Title:       "In-Memory Key-Value Store",
		Description: "Provides an in-memory key-value store",
		New: func(config config.ModuleConfig) (routing.Module, error) {
			return &MemoryKV{config: config, logger: CreateLogger(config), store: make(map[string]any)}, nil
		},
	})
}

type MemoryKV struct {
	config config.ModuleConfig
	ctx    context.Context
	router routing.Router
	store  map[string]any
	logger *slog.Logger
	mu     sync.Mutex
	cancel context.CancelFunc
}

func (sc *MemoryKV) Start(ctx context.Context, router routing.Router) error {
	sc.logger.Debug("running")
	sc.mu.Lock()
	sc.router = router
	moduleContext, cancel := context.WithCancel(ctx)
	sc.ctx = moduleContext
	sc.cancel = cancel

	sc.mu.Unlock()
	<-sc.ctx.Done()
	sc.logger.Debug("done")
	return nil
}

func (sc *MemoryKV) Stop() {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	if sc.cancel != nil {
		defer sc.cancel()
	}
}

func (sc *MemoryKV) Set(ctx context.Context, key string, value any) error {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	sc.store[key] = value
	return nil
}

func (sc *MemoryKV) Get(ctx context.Context, key string) (any, error) {
	sc.mu.Lock()
	defer sc.mu.Unlock()
	value, ok := sc.store[key]
	if !ok {
		return nil, fmt.Errorf("key not found")
	}
	return value, nil
}
