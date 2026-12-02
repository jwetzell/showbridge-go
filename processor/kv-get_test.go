package processor_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/internal/mock"
	"github.com/jwetzell/showbridge-go/processor"
	"github.com/jwetzell/showbridge-go/routing"
)

func TestGoodKvGet(t *testing.T) {

	testCases := []struct {
		name         string
		presetValues map[string]any
		params       map[string]any
		payload      any
		expected     any
	}{
		{
			name: "basic key",
			presetValues: map[string]any{
				"test": "hello",
			},
			params: map[string]any{
				"module": "test",
				"key":    "test",
			},
			payload:  "hello",
			expected: "hello",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			registration, ok := processor.GetProcessorRegistration("kv.get")
			if !ok {
				t.Fatalf("kv.get processor not registered")
			}

			processorInstance, err := registration.New(config.ProcessorConfig{
				Type:   "kv.get",
				Params: testCase.params,
			})

			if err != nil {
				t.Fatalf("kv.get failed to create processor: %s", err)
			}

			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{
				Payload: testCase.payload,
			}, mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestKVModule("test", testCase.presetValues, nil, nil),
			}), nil)

			if err != nil {
				t.Fatalf("kv.get processing failed: %s", err)
			}

			if !reflect.DeepEqual(got.Payload, testCase.expected) {
				t.Fatalf("kv.get got payload: %+v, expected %+v", got.Payload, testCase.expected)
			}
		})
	}
}

func TestBadKvGet(t *testing.T) {
	tests := []struct {
		name          string
		params        map[string]any
		payload       any
		moduleManager routing.ModuleManager
		errorString   string
	}{
		{
			name:    "no module param",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"key": "test",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestKVModule("test", nil, nil, nil),
			}),
			errorString: "kv.get module error: not found",
		},
		{
			name:    "non string module",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": 1,
				"key":    "test",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestKVModule("test", nil, nil, nil),
			}),
			errorString: "kv.get module error: not a string",
		},
		{
			name:    "no key param",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestKVModule("test", nil, nil, nil),
			}),
			errorString: "kv.get key error: not found",
		},
		{
			name:    "non string key",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"key":    1,
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestKVModule("test", nil, nil, nil),
			}),
			errorString: "kv.get key error: not a string",
		},
		{
			name:    "no modules",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"key":    "test",
			},
			moduleManager: nil,
			errorString:   "kv.get module manager is nil",
		},
		{
			name:    "module not found",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"key":    "test",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{}),
			errorString:   "kv.get unable to find module with id: test",
		},
		{
			name:    "module not a kv module",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"key":    "test",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestDBModule("test"),
			}),
			errorString: "kv.get module with id test is not a KeyValueModule",
		},
		{
			name:    "module get error",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"key":    "test",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestKVModule("test", nil, fmt.Errorf("get error"), nil),
			}),
			errorString: "kv.get error getting key: get error",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			registration, ok := processor.GetProcessorRegistration("kv.get")
			if !ok {
				t.Fatalf("kv.get processor not registered")
			}

			processorInstance, err := registration.New(config.ProcessorConfig{
				Type:   "kv.get",
				Params: test.params,
			})

			if err != nil {
				if test.errorString != err.Error() {
					t.Fatalf("kv.get got error '%s', expected '%s'", err.Error(), test.errorString)
				}
				return
			}

			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{Payload: test.payload}, test.moduleManager, nil)

			if err == nil {
				t.Fatalf("kv.get expected to fail but got payload: %+v", got)
			}

			if err.Error() != test.errorString {
				t.Fatalf("kv.get got error '%s', expected '%s'", err.Error(), test.errorString)
			}
		})
	}
}
