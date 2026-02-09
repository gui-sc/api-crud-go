package pgx

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gui-sc/api-crud/pkg/dependency/helper/env"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

func (r *DefaultPgx) Client(ctx *context.Context, env *env.ConfigEnvironment, logger *logrus.Logger, database string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(fmt.Sprintf("postgres://%s:%s@%s:%s/%s", env.DB_USER, env.DB_PASSWORD, env.DB_HOST, env.DB_PORT, database))

	if err != nil {
		return nil, err
	}

	maxCons, err := strconv.Atoi(env.DB_POOL_MAX_OPEN)

	if err != nil {
		return nil, err
	}

	config.MaxConns = int32(maxCons)

	pool, err := pgxpool.NewWithConfig(*ctx, config)

	if err != nil {
		return nil, err
	}

	logger.Infof("PGX client for %s initialized", database)

	return pool, nil
}
