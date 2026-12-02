package mock

import (
	"context"
	"database/sql"

	"github.com/jwetzell/showbridge-go/routing"
)

func NewTestDBModule(id string) *TestDBModule {
	return &TestDBModule{
		id: id,
	}
}

type TestDBModule struct {
	id string
	db *sql.DB
}

func (m *TestDBModule) Start(ctx context.Context, router routing.Router) error {
	<-ctx.Done()
	return nil
}

func (m *TestDBModule) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if m.db == nil {
		db, err := sql.Open("sqlite3", ":memory:")
		if err != nil {
			return nil, err
		}

		_, err = db.Exec(`
		CREATE TABLE test (
			id INTEGER PRIMARY KEY,
			value TEXT
		);
		INSERT INTO test (id, value) VALUES (1, 'test-1'), (2, 'test-2');
		
		`)
		if err != nil {
			return nil, err
		}
		m.db = db
	}
	return m.db.QueryContext(ctx, query, args...)
}

func (m *TestDBModule) Stop() {}
