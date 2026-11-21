package db_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anji907/url-shortener/backend/internal/repository/db"
)

func testDSN() string {
	if v := os.Getenv("TEST_DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://app:app@localhost:5432/shortener?sslmode=disable"
}

func TestCreateAndGetLink(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	q := db.New(pool)
	code := "t" + t.Name()[:6]
	t.Cleanup(func() { pool.Exec(ctx, "DELETE FROM links WHERE code = $1", code) })

	if _, err := q.CreateLink(ctx, db.CreateLinkParams{Code: code, LongUrl: "https://example.com"}); err != nil {
		t.Fatal(err)
	}

	got, err := q.GetLinkByCode(ctx, code)
	if err != nil {
		t.Fatal(err)
	}
	if got.LongUrl != "https://example.com" {
		t.Errorf("long_url = %q", got.LongUrl)
	}

	// 同じコードは主キー重複になる
	_, err = q.CreateLink(ctx, db.CreateLinkParams{Code: code, LongUrl: "https://example.org"})
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		t.Errorf("expected unique violation, got %v", err)
	}

	// 存在しないコードは ErrNoRows
	if _, err := q.GetLinkByCode(ctx, "nonexistent"); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("expected ErrNoRows, got %v", err)
	}
}
