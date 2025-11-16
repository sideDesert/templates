package infra

import (
	"go.uber.org/fx"
)

var Module = fx.Module(
	"user",
	fx.Provide(),
)
