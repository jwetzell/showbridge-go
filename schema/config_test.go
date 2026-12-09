package schema_test

import (
	"testing"

	"github.com/jwetzell/showbridge-go/schema"
	"github.com/stretchr/testify/require"
)

func TestGoodApplyDefaults(t *testing.T) {

	testCases := []struct {
		name     string
		input    *map[string]any
		expected any
	}{
		{
			name:  "empty config",
			input: &map[string]any{},
			expected: map[string]any{
				"api": map[string]any{
					"enabled": false,
					"port":    float64(8080),
				},
				"modules": []interface{}{},
				"routes":  []interface{}{},
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {

			err := schema.ApplyDefaults(testCase.input)

			require.NoError(t, err)
			require.Equal(t, testCase.expected, *testCase.input)
		})
	}

}

func TestGoodValidateConfig(t *testing.T) {

	testCases := []struct {
		name  string
		input map[string]any
	}{
		{
			name:  "empty config",
			input: map[string]any{},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {

			err := schema.ValidateConfig(testCase.input)
			require.NoError(t, err)
		})
	}

}
