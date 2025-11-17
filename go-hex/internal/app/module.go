package app

import (
	"context"
	"fmt"

	"github.com/sideDesert/go-hex/internal/config"
	"github.com/sideDesert/go-hex/internal/features"
	"github.com/sideDesert/go-hex/internal/infra"
	infraHttp "github.com/sideDesert/go-hex/internal/infra/http"
	"github.com/sideDesert/go-hex/internal/pkg/logger"
	"go.uber.org/fx"
)

func StartServer(lc fx.Lifecycle, cfg *config.Config, lgr logger.Logger, app *infraHttp.FiberApp) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			addr := fmt.Sprintf(":%s", cfg.HTTP.Port)

			lgr.Info(
				"🚀 Starting HTTP server...",
				logger.Field{Key: "address", Value: addr},
				logger.Field{Key: "env", Value: cfg.App.Env},
			)

			go func() {
				if err := app.Listen(addr); err != nil {
					panic(err)
				}
			}()
			return nil
		},

		OnStop: func(ctx context.Context) error {
			lgr.Info("🛑 Shutting down HTTP server...")
			return app.Shutdown()
		},
	})
}

var Module = fx.Module(
	"app",
	config.Module,
	infra.Module,
	features.Module,
	fx.Invoke(StartServer),
)
