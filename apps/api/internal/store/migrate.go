package store

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"agentfic/api/migrations"
)

func Migrate(ctx context.Context, databaseURL, direction string) error {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("abrir banco: %w", err)
	}
	defer func() { _ = db.Close() }()

	goose.SetLogger(goose.NopLogger())
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("definir dialeto: %w", err)
	}

	switch direction {
	case "up":
		err = goose.UpContext(ctx, db, ".")
	case "down":
		err = goose.DownContext(ctx, db, ".")
	case "status":
		err = goose.StatusContext(ctx, db, ".")
	default:
		return fmt.Errorf("direção desconhecida: %q (use up, down ou status)", direction)
	}
	if err != nil {
		return fmt.Errorf("migração %s: %w", direction, err)
	}
	return nil
}
