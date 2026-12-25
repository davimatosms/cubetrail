package memory

import (
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
}

func sqlFile(script string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(script)} }

func TestEveryConnectionHasSafetyPragmas(t *testing.T) {
	store := openTestStore(t)
	// Holding connections open forces the pool to create new ones.
	for range 3 {
		conn, err := store.db.Conn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		var foreignKeys, busyTimeout int
		var journalMode string
		for pragma, target := range map[string]any{"foreign_keys": &foreignKeys, "busy_timeout": &busyTimeout, "journal_mode": &journalMode} {
			if err := conn.QueryRowContext(t.Context(), "PRAGMA "+pragma).Scan(target); err != nil {
				t.Fatal(err)
			}
		}
		if foreignKeys != 1 || busyTimeout != 10000 || journalMode != "wal" {
			t.Fatalf("foreign_keys=%d busy_timeout=%d journal_mode=%s", foreignKeys, busyTimeout, journalMode)
		}
	}
}

func TestMigrationsRunOnceAndResume(t *testing.T) {
	folder := "pasta com espaço #1?"
	if runtime.GOOS == "windows" {
		folder = "pasta com espaço #1" // Windows refuses the question mark.
	}
	path := filepath.Join(t.TempDir(), folder, "ade.db")
	if err := os.Mkdir(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"0001.sql": sqlFile("CREATE TABLE a (x INTEGER); INSERT INTO a VALUES (1);")}
	for range 2 {
		db, err := openDatabase(t.Context(), path, files)
		if err != nil {
			t.Fatal(err)
		}
		db.Close()
		files["0002.sql"] = sqlFile("INSERT INTO a VALUES (2);")
	}

	db, err := openDatabase(t.Context(), path, files)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var rows int
	if err := db.QueryRow("SELECT count(*) FROM a").Scan(&rows); err != nil || rows != 2 {
		t.Fatalf("rows=%d err=%v, want 2", rows, err)
	}
}

func TestFailedMigrationLeavesNothingBehind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ade.db")
	broken := fstest.MapFS{"0001.sql": sqlFile("CREATE TABLE a (x INTEGER); INSERT INTO missing VALUES (1);")}
	if _, err := openDatabase(t.Context(), path, broken); err == nil {
		t.Fatal("expected an error")
	}
	fixed := fstest.MapFS{"0001.sql": sqlFile("CREATE TABLE a (x INTEGER);")}
	db, err := openDatabase(t.Context(), path, fixed)
	if err != nil {
		t.Fatalf("retry after failure: %v", err)
	}
	defer db.Close()
}

func TestOpenRefusesNewerDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ade.db")
	db, err := sql.Open("sqlite", dataSourceName(path))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("PRAGMA user_version = 999"); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err := Open(t.Context(), path); err == nil || !strings.Contains(err.Error(), "newer version") {
		t.Fatalf("got %v", err)
	}
}

func TestConcurrentReadThenWriteTransactionsNeverFail(t *testing.T) {
	store := openTestStore(t)
	const writers, writesEach = 8, 25

	var group sync.WaitGroup
	for range writers {
		group.Go(func() {
			for range writesEach {
				err := store.inTransaction(t.Context(), func(tx *sql.Tx) error {
					var steps int
					if err := tx.QueryRow("SELECT max_steps FROM agents WHERE id = 'coder'").Scan(&steps); err != nil {
						return err
					}
					_, err := tx.Exec("UPDATE agents SET max_steps = ? WHERE id = 'coder'", steps+1)
					return err
				})
				if err != nil {
					t.Error(err)
				}
			}
		})
	}
	group.Wait()

	var steps int
	if err := store.db.QueryRow("SELECT max_steps FROM agents WHERE id = 'coder'").Scan(&steps); err != nil {
		t.Fatal(err)
	}
	if want := 8 + writers*writesEach; steps != want {
		t.Fatalf("lost updates: got %d, want %d", steps, want)
	}
}
