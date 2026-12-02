package processor_test

import (
	"reflect"
	"testing"

	"github.com/jwetzell/showbridge-go/config"
	"github.com/jwetzell/showbridge-go/internal/mock"
	"github.com/jwetzell/showbridge-go/processor"
	"github.com/jwetzell/showbridge-go/routing"
	_ "github.com/mattn/go-sqlite3"
)

func TestGoodDbQuery(t *testing.T) {

	testCases := []struct {
		name     string
		params   map[string]any
		payload  any
		expected any
	}{
		{
			name: "basic query",
			params: map[string]any{
				"module": "test",
				"query":  "select value from test where id = 1;",
			},
			payload:  "",
			expected: map[string]any{"value": "test-1"},
		},
		{
			name: "template query",
			params: map[string]any{
				"module": "test",
				"query":  "select value from test where id = {{.Payload}};",
			},
			payload:  "1",
			expected: map[string]any{"value": "test-1"},
		},
		{
			name: "multiple rows",
			params: map[string]any{
				"module": "test",
				"query":  "select * from test;",
			},
			payload: "",
			expected: []map[string]any{
				{"id": int64(1), "value": "test-1"},
				{"id": int64(2), "value": "test-2"},
			},
		},
		{
			name: "no rows",
			params: map[string]any{
				"module": "test",
				"query":  "select * from test where id = -1;",
			},
			payload:  "",
			expected: nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			registration, ok := processor.GetProcessorRegistration("db.query")
			if !ok {
				t.Fatalf("db.query processor not registered")
			}

			processorInstance, err := registration.New(config.ProcessorConfig{
				Type:   "db.query",
				Params: testCase.params,
			})

			if err != nil {
				t.Fatalf("db.query failed to create processor: %s", err)
			}

			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{
				Payload: testCase.payload,
			}, mock.TestModuleManager{
				"test": mock.NewTestDBModule("test"),
			}, nil)

			if err != nil {
				t.Fatalf("db.query processing failed: %s", err)
			}

			if !reflect.DeepEqual(got.Payload, testCase.expected) {
				t.Fatalf("db.query got payload: %+v, expected %+v", got.Payload, testCase.expected)
			}
		})
	}
}

func TestBadDbQuery(t *testing.T) {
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
				"query": "SELECT sqlite_version();",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestDBModule("test"),
			}),
			errorString: "db.query module error: not found",
		},
		{
			name:    "non string module",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": 1,
				"query":  "SELECT sqlite_version();",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestDBModule("test"),
			}),
			errorString: "db.query module error: not a string",
		},
		{
			name:    "no query param",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestDBModule("test"),
			}),
			errorString: "db.query query error: not found",
		},
		{
			name:    "non string query",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"query":  1,
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestDBModule("test"),
			}),
			errorString: "db.query query error: not a string",
		},
		{
			name:    "query template syntax error",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"query":  "select * from {{",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestDBModule("test"),
			}),
			errorString: "template: query:1: unclosed action",
		},
		{
			name:    "query template error",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"query":  "select * from {{.Data}}",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestDBModule("test"),
			}),
			errorString: "template: query:1:16: executing \"query\" at <.Data>: can't evaluate field Data in type processor.templateData",
		},
		{
			name:    "query error",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"query":  "select * from asdf;",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestDBModule("test"),
			}),
			errorString: "db.query error executing query: no such table: asdf",
		},
		{
			name:    "no modules",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"query":  "select * from test;",
			},
			moduleManager: nil,
			errorString:   "db.query module manager is nil",
		},
		{
			name:    "module not found",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"query":  "select * from test;",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{}),
			errorString:   "db.query unable to find module with id: test",
		},
		{
			name:    "module not a DatabaseModule",
			payload: mock.TestStruct{Data: "hello"},
			params: map[string]any{
				"module": "test",
				"query":  "select * from test;",
			},
			moduleManager: mock.TestModuleManager(map[string]routing.Module{
				"test": mock.NewTestKVModule("test", nil, nil, nil),
			}),
			errorString: "db.query module with id test is not a DatabaseModule",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			registration, ok := processor.GetProcessorRegistration("db.query")
			if !ok {
				t.Fatalf("db.query processor not registered")
			}

			processorInstance, err := registration.New(config.ProcessorConfig{
				Type:   "db.query",
				Params: test.params,
			})

			if err != nil {
				if test.errorString != err.Error() {
					t.Fatalf("db.query got error '%s', expected '%s'", err.Error(), test.errorString)
				}
				return
			}

			got, err := EvaluateProcessFunc(processorInstance, t.Context(), routing.WrappedPayload{
				Payload: test.payload,
			}, test.moduleManager, nil)

			if err == nil {
				t.Fatalf("db.query expected to fail but got payload: %+v", got)
			}

			if err.Error() != test.errorString {
				t.Fatalf("db.query got error '%s', expected '%s'", err.Error(), test.errorString)
			}
		})
	}
}
