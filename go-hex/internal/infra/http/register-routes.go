package http

import (
	"context"
	"strings"

	pkgHttp "github.com/sideDesert/go-hex/internal/pkg/http"
	"go.uber.org/fx"
)

type Params struct {
	fx.In

	App    *FiberApp
	Routes []pkgHttp.RouteMap `group:"routes"`
}

func RegisterRoutes(lc fx.Lifecycle, p Params) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {

			raw := p.App.App() // actual *fiber.App

			for _, routeMap := range p.Routes {
				for pattern, handler := range routeMap {

					// pattern: "GET /users"
					parts := strings.SplitN(pattern, " ", 2)
					method := parts[0]
					path := parts[1]

					switch method {
					case "GET":
						raw.Get(path, handler)
					case "POST":
						raw.Post(path, handler)
					case "PUT":
						raw.Put(path, handler)
					case "DELETE":
						raw.Delete(path, handler)
					default:
						panic("unsupported method " + method)
					}
				}
			}

			return nil
		},
	})
}
