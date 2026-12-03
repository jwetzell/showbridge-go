package module_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/internal/mock"
	"github.com/jwetzell/showbridge-go/module"
	"github.com/jwetzell/showbridge-go/routing"
	"github.com/stretchr/testify/require"
)

func TestModuleBadRegistrationNoType(t *testing.T) {
	defer func() {
		r := recover()
		require.NotNil(t, r)
	}()

	module.RegisterModule(module.ModuleRegistration{
		Type: "",
		New: func(config config.ModuleConfig) (routing.Module, error) {
			return mock.NewTestModule("test"), nil
		},
	})
}

func TestModuleBadRegistrationNoNew(t *testing.T) {
	defer func() {
		r := recover()
		require.NotNil(t, r)
	}()

	module.RegisterModule(module.ModuleRegistration{
		Type: "module.test",
		New:  nil,
	})
}

func TestModuleBadRegistrationExistingType(t *testing.T) {
	defer func() {
		r := recover()
		require.NotNil(t, r)
	}()

	module.RegisterModule(module.ModuleRegistration{
		Type: "module.test",
		New: func(config config.ModuleConfig) (routing.Module, error) {
			return mock.NewTestModule("test"), nil
		},
	})

	module.RegisterModule(module.ModuleRegistration{
		Type: "module.test",
		New: func(config config.ModuleConfig) (routing.Module, error) {
			return mock.NewTestModule("test"), nil
		},
	})
}
