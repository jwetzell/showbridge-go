//go:build cgo

package module_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/module"
	"github.com/jwetzell/showbridge-go/routing"
	"github.com/stretchr/testify/require"
)

func TestMemoryKV(t *testing.T) {
	registration, ok := module.GetModuleRegistration("memory.kv")
	if !ok {
		t.Fatalf("memory.kv module not registered")
	}

	moduleInstance, err := registration.New(config.ModuleConfig{
		Id:   "test",
		Type: "memory.kv",
	})

	require.NoError(t, err)

	require.NotNil(t, moduleInstance)

	kvModule, ok := moduleInstance.(routing.KeyValueModule)
	require.True(t, ok)
	err = kvModule.Set(t.Context(), "testKey", "testValue")
	require.NoError(t, err)

	value, err := kvModule.Get(t.Context(), "testKey")
	require.NoError(t, err)
	require.Equal(t, "testValue", value)
}
