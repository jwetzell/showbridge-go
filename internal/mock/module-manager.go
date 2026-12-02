package mock

import "github.com/jwetzell/showbridge-go/routing"

type TestModuleManager map[string]routing.Module

func (tmm TestModuleManager) GetModule(name string) (routing.Module, bool) {
	mod, ok := tmm[name]
	return mod, ok
}
