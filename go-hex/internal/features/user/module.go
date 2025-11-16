package user

import (
	httpAdapter "github.com/sideDesert/go-hex/internal/features/user/adapters/http"
	"github.com/sideDesert/go-hex/internal/features/user/core"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"user",
	fx.Provide(
		core.NewUserService,
		httpAdapter.NewUserHandler,
	),
)
