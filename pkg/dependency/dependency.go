package dependency

import (
	"github.com/gui-sc/api-crud/pkg/dependency/helper"
	"github.com/gui-sc/api-crud/pkg/dependency/service"
)

type Dependency struct {
	Helper  *helper.Helpers
	Service *service.Services
}
