package postgres

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/BlVladimir/GolangCourse/internal/domain"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	sharedRepo      *Repository
	sharedContainer *tcpostgres.PostgresContainer
)

func TestMain(m *testing.M) {
	code := runTests(m)
	os.Exit(code)
}

func runTests(m *testing.M) int {
	ctx := context.Background()

	pgContainer, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "SKIP: cannot start postgres container: %v\n", err)
		return 0
	}
	defer func() {
		if err := pgContainer.Terminate(context.Background()); err != nil {
			fmt.Fprintf(os.Stderr, "terminate: %v\n", err)
		}
	}()

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Fprintf(os.Stderr, "connection string: %v\n", err)
		return 1
	}

	repo, err := New(ctx, dsn)
	if err != nil {
		fmt.Fprintf(os.Stderr, "new repo: %v\n", err)
		return 1
	}

	if err := repo.Migrate(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		return 1
	}

	sharedRepo = repo
	sharedContainer = pgContainer

	return m.Run()
}

func truncate(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	if _, err := sharedRepo.pool.Exec(ctx, "TRUNCATE movies RESTART IDENTITY"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

func requireRepo(t *testing.T) *Repository {
	t.Helper()
	if sharedRepo == nil {
		t.Skip("integration tests skipped: postgres container not available")
	}
	return sharedRepo
}

func testMovie(id int, title string) domain.Movie {
	return domain.Movie{ID: id, Title: title, Year: 2000}
}
