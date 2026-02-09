package container

import (
	"context"

	"github.com/gui-sc/api-crud/pkg/dependency"
	"github.com/gui-sc/api-crud/pkg/dependency/helper"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/env"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/http"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/logger"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/router"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/validator"
	"github.com/gui-sc/api-crud/pkg/dependency/service"
	"github.com/gui-sc/api-crud/pkg/dependency/service/pgx"
	"github.com/gui-sc/api-crud/pkg/domain"
	"github.com/gui-sc/api-crud/pkg/domain/task"
)

func New(ctx context.Context, envPath string) (context.Context, *dependency.Dependency, *domain.Domains, error) {
	logger := logger.NewLoggerService().InitLogger(envPath)

	_validator := validator.NewValidatorService().InitValidator()

	environments, err := env.NewEnvService().InitEnv(envPath, logger, _validator)

	if err != nil {
		return nil, nil, nil, err
	}

	pgxClient, err := pgx.NewPgxService().Client(&ctx, environments, logger, environments.DB_DATABASE)

	router := router.NewRouterService().InitGin(environments)

	dependencies := dependency.Dependency{
		Helper: &helper.Helpers{
			Logger:         logger,
			Env:            environments,
			Router:         router,
			HttpResponse:   http.NewResponseService(),
			HttpError:      http.NewErrorService(),
			RequestHandler: http.NewRequestHandler(),
			ParseSchema:    validator.NewSchemaValidatorService(),
		},
		Service: &service.Services{
			PgxClient: pgxClient,
		},
	}

	domains := domain.Domains{
		Task: task.NewHandler(),
	}

	logger.Info("Container initialized")

	return ctx, &dependencies, &domains, nil
}
