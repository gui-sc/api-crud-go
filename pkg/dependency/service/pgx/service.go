package pgx

import (
	"context"

	"github.com/gui-sc/api-crud/pkg/dependency/helper/env"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

type Pgx interface {
	Client(ctx *context.Context, env *env.ConfigEnvironment, logger *logrus.Logger, database string) (*pgxpool.Pool, error)
}

type DefaultPgx struct{}

func NewPgxService() Pgx {
	return &DefaultPgx{}
}
