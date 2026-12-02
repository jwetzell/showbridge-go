package processor

import (
	"testing"

	"github.com/jwetzell/showbridge-go/internal/mock"
	"github.com/jwetzell/showbridge-go/routing"
	"github.com/stretchr/testify/require"
)

func TestGoodKVGetter(t *testing.T) {

	testKVGetter := kvGetter{
		ctx: t.Context(),
		mm: mock.TestModuleManager(map[string]routing.Module{
			"test": mock.NewTestKVModule("test", map[string]any{"key": 100}, nil, nil),
		}),
	}

	value, err := testKVGetter.Get("test", "key")
	require.NoError(t, err)
	require.Equal(t, 100, value)
}
