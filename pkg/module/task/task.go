package task

import (
	"context"

	"github.com/gui-sc/api-crud/pkg/dependency"
)

func CreateTable(ctx context.Context, dependencies *dependency.Dependency) error {
	_, err := dependencies.Service.PgxClient.Exec(ctx,
		`
		CREATE TABLE IF NOT EXISTS tasks (
			id SERIAL PRIMARY KEY,
			title text NOT NULL,
			description text,
			status numeric NOT NULL,
			priority numeric NOT NULL,
			due_date date NOT NULL,
			tags text NOT NULL,
			created_at date NOT NULL DEFAULT now(),
			updated_at date NOT NULL DEFAULT now()
		)
	`)

	return err
}
