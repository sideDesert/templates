package user

import (
	db "github.com/sideDesert/go-hex/internal/features/user/adapters/db"
	httpAdapter "github.com/sideDesert/go-hex/internal/features/user/adapters/http"
	"github.com/sideDesert/go-hex/internal/features/user/core"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"user",
	fx.Provide(
		core.NewUserService,
		// Adapters
		db.NewUserRepositorySQLite,
		httpAdapter.NewUserHandler,
		// Routes
		fx.Annotate(
			httpAdapter.Routes,
			fx.ResultTags(`group:"routes"`),
		),
	),
)
