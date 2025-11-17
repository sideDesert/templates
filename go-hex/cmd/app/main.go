package main

import (
	"github.com/sideDesert/go-hex/internal/app"
	"go.uber.org/fx"
)

func main() {
	app := fx.New(
		app.Module,
	)

	app.Run()
}
