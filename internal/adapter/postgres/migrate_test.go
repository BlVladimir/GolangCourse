package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/BlVladimir/GolangCourse/internal/domain"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestRepositoryMigrate(t *testing.T) {
	if sharedContainer == nil {
		t.Skip("integration tests skipped")
	}
	ctx := context.Background()

	host, err := sharedContainer.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := sharedContainer.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatal(err)
	}

	adminDSN := fmt.Sprintf("postgres://test:test@%s:%s/testdb?sslmode=disable", host, port.Port())
	adminDB, err := sql.Open("pgx", adminDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer adminDB.Close()

	const cleanDB = "migrate_clean_db"
	if _, err := adminDB.ExecContext(ctx, "DROP DATABASE IF EXISTS "+cleanDB); err != nil {
		t.Fatal(err)
	}
	if _, err := adminDB.ExecContext(ctx, "CREATE DATABASE "+cleanDB); err != nil {
		t.Fatal(err)
	}

	cleanDSN := fmt.Sprintf("postgres://test:test@%s:%s/%s?sslmode=disable", host, port.Port(), cleanDB)
	repo, err := New(ctx, cleanDSN)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer repo.pool.Close()

	if err := repo.Migrate(ctx); err != nil {
		t.Fatalf("first migrate: %v", err)
	}

	var colCount int
	err = repo.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM information_schema.columns
		 WHERE table_name = 'movies'`).Scan(&colCount)
	if err != nil {
		t.Fatal(err)
	}
	if colCount != 9 {
		t.Errorf("movies has %d columns, want 9 (id, title, year, director + 5 optional)", colCount)
	}

	var migrations int
	err = repo.pool.QueryRow(ctx, "SELECT COUNT(*) FROM goose_db_version WHERE is_applied = true").Scan(&migrations)
	if err != nil {
		t.Fatal(err)
	}
	if migrations < 2 {
		t.Errorf("expected >= 2 applied migrations, got %d", migrations)
	}

	if err := repo.Migrate(ctx); err != nil {
		t.Fatalf("second migrate (must be idempotent): %v", err)
	}

	if err := repo.UpsertMovie(ctx, domain.Movie{ID: 1, Title: "Solaris", Year: 1972, Director: "Tarkovsky"}); err != nil {
		t.Fatalf("upsert after migrate: %v", err)
	}
}
