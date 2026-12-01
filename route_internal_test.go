package showbridge

import (
	"testing"

	"github.com/jwetzell/showbridge-go/routing"
	"github.com/stretchr/testify/require"
)

func TestNilProcessFunc(t *testing.T) {

	testRoute := Route{}

	err := testRoute.ProcessPayload(t.Context(), routing.WrappedPayload{}, nil, nil)
	require.EqualError(t, err, "route is missing a process function")

}
