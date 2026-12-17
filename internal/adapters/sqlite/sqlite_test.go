package sqlite_test

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/jmmorell/mealmanager/internal/adapters/sqlite"
)

func TestOpenAppliesMigrationsAndPingSucceeds(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	version, err := db.SchemaVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if version < 1 {
		t.Errorf("SchemaVersion = %d, want migrations applied", version)
	}
	if err := db.Ping(ctx); err != nil {
		t.Errorf("Ping: %v", err)
	}
}

func TestOpenKeepsTheSchemaWhenReopeningADatabase(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "with space.db")

	first, err := sqlite.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := first.SchemaVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := sqlite.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = second.Close() })

	got, err := second.SchemaVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("SchemaVersion after reopening = %d, want %d", got, want)
	}
}

// An MCP client starts a server for each session, so several processes can find
// the same database without its schema at once.
func TestSimultaneousOpensOfANewDatabaseAllSucceed(t *testing.T) {
	const rounds, opens = 3, 8
	for round := range rounds {
		path := filepath.Join(t.TempDir(), fmt.Sprintf("round-%d.db", round))
		start := make(chan struct{})
		var wg sync.WaitGroup
		for range opens {
			wg.Go(func() {
				<-start
				db, err := sqlite.Open(context.Background(), path)
				if err != nil {
					t.Errorf("round %d: %v", round, err)
					return
				}
				if err := db.Close(); err != nil {
					t.Errorf("round %d: close: %v", round, err)
				}
			})
		}
		close(start)
		wg.Wait()
	}
}

func TestOpenFailsWhenTheDatabaseCannotBeCreated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing-dir", "test.db")

	db, err := sqlite.Open(context.Background(), path)
	if err == nil {
		_ = db.Close()
		t.Fatal("Open succeeded in a directory that does not exist")
	}
}

func TestPingFailsAfterClose(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	if err := db.Ping(ctx); err == nil {
		t.Error("Ping succeeded on a closed database")
	}
}
