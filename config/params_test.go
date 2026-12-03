package config_test

import (
	"encoding/json"
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/stretchr/testify/require"
)

func TestGoodStringParamsJSON(t *testing.T) {
	testCases := []struct {
		name       string
		paramsJSON string
		key        string
		expected   string
	}{
		{
			name:       "string param",
			paramsJSON: `{"key": "value"}`,
			key:        "key",
			expected:   "value",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			value, err := params.GetString(testCase.key)
			require.NoError(t, err)
			require.Equal(t, testCase.expected, value)
		})
	}
}

func TestBadStringParamsJSON(t *testing.T) {
	testCases := []struct {
		name        string
		paramsJSON  string
		key         string
		returnError error
	}{
		{
			name:        "key not found",
			paramsJSON:  `{"key": "value"}`,
			key:         "test",
			returnError: config.ErrParamNotFound,
		},
		{
			name:        "not a string",
			paramsJSON:  `{"key": 1}`,
			key:         "key",
			returnError: config.ErrParamNotString,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			_, err = params.GetString(testCase.key)
			require.Error(t, err)
			require.EqualError(t, err, testCase.returnError.Error())
		})
	}
}

func TestGoodIntParamsJSON(t *testing.T) {
	testCases := []struct {
		name       string
		paramsJSON string
		key        string
		expected   int
	}{
		{
			name:       "int param",
			paramsJSON: `{"key": 1}`,
			key:        "key",
			expected:   1,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			value, err := params.GetInt(testCase.key)
			require.NoError(t, err)
			require.Equal(t, testCase.expected, value)
		})
	}
}

func TestBadIntParamsJSON(t *testing.T) {
	testCases := []struct {
		name        string
		paramsJSON  string
		key         string
		returnError error
	}{
		{
			name:        "key not found",
			paramsJSON:  `{"key": 1}`,
			key:         "test",
			returnError: config.ErrParamNotFound,
		},
		{
			name:        "not a number",
			paramsJSON:  `{"key": "1"}`,
			key:         "key",
			returnError: config.ErrParamNotNumber,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			_, err = params.GetInt(testCase.key)
			require.Error(t, err)
			require.EqualError(t, err, testCase.returnError.Error())
		})
	}
}

func TestGoodFloat32ParamsJSON(t *testing.T) {
	testCases := []struct {
		name       string
		paramsJSON string
		key        string
		expected   float32
	}{
		{
			name:       "no decimal param",
			paramsJSON: `{"key": 1}`,
			key:        "key",
			expected:   1,
		},
		{
			name:       "float param",
			paramsJSON: `{"key": 1.23}`,
			key:        "key",
			expected:   1.23,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			value, err := params.GetFloat32(testCase.key)
			require.NoError(t, err)
			require.Equal(t, testCase.expected, value)
		})
	}
}

func TestBadFloat32ParamsJSON(t *testing.T) {
	testCases := []struct {
		name        string
		paramsJSON  string
		key         string
		returnError error
	}{
		{
			name:        "key not found",
			paramsJSON:  `{"key": 1}`,
			key:         "test",
			returnError: config.ErrParamNotFound,
		},
		{
			name:        "not a number",
			paramsJSON:  `{"key": "1"}`,
			key:         "key",
			returnError: config.ErrParamNotNumber,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			_, err = params.GetFloat32(testCase.key)
			require.Error(t, err)
			require.EqualError(t, err, testCase.returnError.Error())
		})
	}
}

func TestGoodFloat64ParamsJSON(t *testing.T) {
	testCases := []struct {
		name       string
		paramsJSON string
		key        string
		expected   float64
	}{
		{
			name:       "no decimal param",
			paramsJSON: `{"key": 1}`,
			key:        "key",
			expected:   1,
		},
		{
			name:       "float param",
			paramsJSON: `{"key": 1.23}`,
			key:        "key",
			expected:   1.23,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			value, err := params.GetFloat64(testCase.key)
			require.NoError(t, err)
			require.Equal(t, testCase.expected, value)
		})
	}
}

func TestBadFloat64ParamsJSON(t *testing.T) {
	testCases := []struct {
		name        string
		paramsJSON  string
		key         string
		returnError error
	}{
		{
			name:        "key not found",
			paramsJSON:  `{"key": 1}`,
			key:         "test",
			returnError: config.ErrParamNotFound,
		},
		{
			name:        "not a number",
			paramsJSON:  `{"key": "1"}`,
			key:         "key",
			returnError: config.ErrParamNotNumber,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			_, err = params.GetFloat64(testCase.key)
			require.Error(t, err)
			require.EqualError(t, err, testCase.returnError.Error())
		})
	}
}

func TestGoodBoolParamsJSON(t *testing.T) {
	testCases := []struct {
		name       string
		paramsJSON string
		key        string
		expected   bool
	}{
		{
			name:       "bool param",
			paramsJSON: `{"key": true}`,
			key:        "key",
			expected:   true,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			value, err := params.GetBool(testCase.key)
			require.NoError(t, err)
			require.Equal(t, testCase.expected, value)
		})
	}
}

func TestBadBoolParamsJSON(t *testing.T) {
	testCases := []struct {
		name        string
		paramsJSON  string
		key         string
		returnError error
	}{
		{
			name:        "key not found",
			paramsJSON:  `{"key": 1}`,
			key:         "test",
			returnError: config.ErrParamNotFound,
		},
		{
			name:        "not a bool",
			paramsJSON:  `{"key": "1"}`,
			key:         "key",
			returnError: config.ErrParamNotBool,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			_, err = params.GetBool(testCase.key)
			require.Error(t, err)
			require.EqualError(t, err, testCase.returnError.Error())
		})
	}
}

func TestGoodStringSliceParamsJSON(t *testing.T) {
	testCases := []struct {
		name       string
		paramsJSON string
		key        string
		expected   []string
	}{
		{
			name:       "string array",
			paramsJSON: `{"key": ["value1", "value2"]}`,
			key:        "key",
			expected:   []string{"value1", "value2"},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			value, err := params.GetStringSlice(testCase.key)
			require.NoError(t, err)
			require.Equal(t, testCase.expected, value)
		})
	}
}

func TestBadStringSliceParamsJSON(t *testing.T) {
	testCases := []struct {
		name        string
		paramsJSON  string
		key         string
		returnError error
	}{
		{
			name:        "key not found",
			paramsJSON:  `{"key": ["value1", "value2"]}`,
			key:         "test",
			returnError: config.ErrParamNotFound,
		},
		{
			name:        "not a slice",
			paramsJSON:  `{"key": "value"}`,
			key:         "key",
			returnError: config.ErrParamNotSlice,
		},
		{
			name:        "not a string slice",
			paramsJSON:  `{"key": ["value1", 2]}`,
			key:         "key",
			returnError: config.ErrParamNotStringSlice,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			_, err = params.GetStringSlice(testCase.key)
			require.Error(t, err)
			require.EqualError(t, err, testCase.returnError.Error())
		})
	}
}

func TestGoodIntSliceParamsJSON(t *testing.T) {
	testCases := []struct {
		name       string
		paramsJSON string
		key        string
		expected   []int
	}{
		{
			name:       "int array",
			paramsJSON: `{"key": [1, 2, 3]}`,
			key:        "key",
			expected:   []int{1, 2, 3},
		},
		{
			name:       "int array with floats",
			paramsJSON: `{"key": [1.0, 2.0, 3.0]}`,
			key:        "key",
			expected:   []int{1, 2, 3},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			value, err := params.GetIntSlice(testCase.key)
			require.NoError(t, err)
			require.Equal(t, testCase.expected, value)
		})
	}
}

func TestBadIntSliceParamsJSON(t *testing.T) {
	testCases := []struct {
		name        string
		paramsJSON  string
		key         string
		returnError error
	}{
		{
			name:        "key not found",
			paramsJSON:  `{"key": ["value1", "value2"]}`,
			key:         "test",
			returnError: config.ErrParamNotFound,
		},
		{
			name:        "not a slice",
			paramsJSON:  `{"key": "value"}`,
			key:         "key",
			returnError: config.ErrParamNotIntSlice,
		},
		{
			name:        "not a int slice",
			paramsJSON:  `{"key": ["value1", 2]}`,
			key:         "key",
			returnError: config.ErrParamNotIntSlice,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			_, err = params.GetIntSlice(testCase.key)
			require.Error(t, err)
			require.EqualError(t, err, testCase.returnError.Error())
		})
	}
}

func TestGoodMapSliceParamsJSON(t *testing.T) {
	testCases := []struct {
		name       string
		paramsJSON string
		key        string
		expected   []map[string]interface{}
	}{
		{
			name:       "simple map slice",
			paramsJSON: `{"key": [{"a": "1", "b": "2"}]}`,
			key:        "key",
			expected:   []map[string]interface{}{{"a": "1", "b": "2"}},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			value, err := params.GetMapSlice(testCase.key)
			require.NoError(t, err)
			require.Equal(t, testCase.expected, value)
		})
	}
}

func TestBadMapSliceParamsJSON(t *testing.T) {
	testCases := []struct {
		name        string
		paramsJSON  string
		key         string
		returnError error
	}{
		{
			name:        "key not found",
			paramsJSON:  `{"key": ["value1", "value2"]}`,
			key:         "test",
			returnError: config.ErrParamNotFound,
		},
		{
			name:        "not a map",
			paramsJSON:  `{"key": 123}`,
			key:         "key",
			returnError: config.ErrParamNotSlice,
		},
		{
			name:        "not a map slice",
			paramsJSON:  `{"key": [123]}`,
			key:         "key",
			returnError: config.ErrParamNotMapSlice,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			_, err = params.GetMapSlice(testCase.key)
			require.Error(t, err)
			require.EqualError(t, err, testCase.returnError.Error())
		})
	}
}

func TestGoodStringMapParamsJSON(t *testing.T) {
	testCases := []struct {
		name       string
		paramsJSON string
		key        string
		expected   map[string]string
	}{
		{
			name:       "simple map",
			paramsJSON: `{"key": {"a": "1", "b": "2"}}`,
			key:        "key",
			expected:   map[string]string{"a": "1", "b": "2"},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			value, err := params.GetStringMap(testCase.key)
			require.NoError(t, err)
			require.Equal(t, testCase.expected, value)
		})
	}
}

func TestBadStringMapParamsJSON(t *testing.T) {
	testCases := []struct {
		name        string
		paramsJSON  string
		key         string
		returnError error
	}{
		{
			name:        "key not found",
			paramsJSON:  `{"key": ["value1", "value2"]}`,
			key:         "test",
			returnError: config.ErrParamNotFound,
		},
		{
			name:        "not a map",
			paramsJSON:  `{"key": 123}`,
			key:         "key",
			returnError: config.ErrParamNotMap,
		},
		{
			name:        "not a string map",
			paramsJSON:  `{"key": {"a": 1}}`,
			key:         "key",
			returnError: config.ErrParamNotStringMap,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			params := config.Params{}
			err := json.Unmarshal([]byte(testCase.paramsJSON), &params)
			require.NoError(t, err)
			_, err = params.GetStringMap(testCase.key)
			require.Error(t, err)
			require.EqualError(t, err, testCase.returnError.Error())
		})
	}
}
