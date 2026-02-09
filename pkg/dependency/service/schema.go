package service

import "github.com/jackc/pgx/v5/pgxpool"

type Services struct {
	PgxClient *pgxpool.Pool
}
