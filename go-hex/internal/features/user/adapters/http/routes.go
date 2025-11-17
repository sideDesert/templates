package http

import (
	pkgHttp "github.com/sideDesert/go-hex/internal/pkg/http"
)

func Routes(h *UserHandler) pkgHttp.RouteMap {
	return pkgHttp.RouteMap{
		"POST /signup": h.Register,
		"GET /health":  h.Health,
	}
}
