package sqlitestore_test

import (
	"context"
	"database/sql"
	"net/url"
	"path/filepath"
	"sync"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/aiviarium/sparrow/go/signin"
	"github.com/aiviarium/sparrow/go/signin/signintest"
	"github.com/aiviarium/sparrow/go/signin/sqlitestore"
)

// open opens path, one writer as the store wants
// (storage.backend.one_writer).
func open(t *testing.T, path string) *sql.DB {
	t.Helper()
	q := url.Values{
		"_pragma": {"busy_timeout(5000)", "journal_mode(wal)", "foreign_keys(1)", "synchronous(off)"},
		"_txlock": {"immediate"},
	}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?"+q.Encode())
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	return db
}

func TestConformance(t *testing.T) {
	signintest.Run(t, func(t *testing.T) func() signin.Storage {
		path := filepath.Join(t.TempDir(), "signin.db")
		var mu sync.Mutex
		var last *sql.DB
		return func() signin.Storage {
			mu.Lock()
			defer mu.Unlock()
			if last != nil {
				_ = last.Close()
			}
			db := open(t, path)
			if err := sqlitestore.Migrate(context.Background(), db); err != nil {
				t.Fatal(err)
			}
			last = db
			return sqlitestore.Storage{DB: db}
		}
	})
}
