package showbridge

import (
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/stretchr/testify/require"
)

func TestGetModule(t *testing.T) {
	testModuleManager := moduleManager{}

	_, ok := testModuleManager.GetModule("test")
	require.False(t, ok)

	testModuleManager["test"], _ = NewModule(config.ModuleConfig{
		Id:   "test",
		Type: "debug.log",
	})
	_, ok = testModuleManager.GetModule("test")
	require.True(t, ok)
}
