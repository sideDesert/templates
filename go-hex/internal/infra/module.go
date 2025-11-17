package infra

import (
	"github.com/sideDesert/go-hex/internal/infra/db/sqlite"
	infraHttp "github.com/sideDesert/go-hex/internal/infra/http"
	"github.com/sideDesert/go-hex/internal/infra/logger"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"infra",
	fx.Provide(
		logger.NewZerologLogger,
		sqlite.NewSQLiteDB,
		infraHttp.NewFiberApp,
	),
	fx.Invoke(
		infraHttp.RegisterRoutes,
	),
)
