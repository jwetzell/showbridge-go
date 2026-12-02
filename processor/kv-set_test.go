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

func TestGoodKvSet(t *testing.T) {

	testCases := []struct {
		name     string
		params   map[string]any
		payload  any
		expected any
	}{
		{
			name: "basic key/value",
			params: map[string]any{
				"module": "test",
				"key":    "test",
			},
			payload:  "test",
			expected: "test",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			registration, ok := processor.GetProcessorRegistration("kv.set")
			if !ok {
				t.Fatalf("kv.set processor not registered")
			}

			processorInstance, err := registration.New(config.ProcessorConfig{
				Type:   "kv.set",
				Params: testCase.params,
			})

			if err != nil {
				t.Fatalf("kv.set failed to create processor: %s", err)
			}

			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{
				Payload: testCase.payload,
			}, mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestKVModule("test", nil, nil, nil),
			}), nil)

			if err != nil {
				t.Fatalf("kv.set processing failed: %s", err)
			}

			if !reflect.DeepEqual(got.Payload, testCase.expected) {
				t.Fatalf("kv.set got payload: %+v, expected %+v", got.Payload, testCase.expected)
			}
		})
	}
}

func TestBadKvSet(t *testing.T) {
	testCases := []struct {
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
			errorString: "kv.set module error: not found",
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
			errorString: "kv.set module error: not a string",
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
			errorString: "kv.set key error: not found",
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
			errorString: "kv.set key error: not a string",
		},
		{
			name:    "no modules",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"key":    "test",
			},
			moduleManager: nil,
			errorString:   "kv.set module manager is nil",
		},
		{
			name:    "module not found",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"key":    "test",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{}),
			errorString:   "kv.set unable to find module with id: test",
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
			errorString: "kv.set module with id test is not a KeyValueModule",
		},
		{
			name:    "module set error",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"key":    "test",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestKVModule("test", nil, nil, fmt.Errorf("set error")),
			}),
			errorString: "kv.set error setting key: set error",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {

			registration, ok := processor.GetProcessorRegistration("kv.set")
			if !ok {
				t.Fatalf("kv.set processor not registered")
			}

			processorInstance, err := registration.New(config.ProcessorConfig{
				Type:   "kv.set",
				Params: testCase.params,
			})

			if err != nil {
				if testCase.errorString != err.Error() {
					t.Fatalf("kv.set got error '%s', expected '%s'", err.Error(), testCase.errorString)
				}
				return
			}

			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{Payload: testCase.payload}, testCase.moduleManager, nil)

			if err == nil {
				t.Fatalf("kv.set expected to fail but got payload: %+v", got)
			}

			if err.Error() != testCase.errorString {
				t.Fatalf("kv.set got error '%s', expected '%s'", err.Error(), testCase.errorString)
			}
		})
	}
}
