package features

import (
	"github.com/sideDesert/go-hex/internal/features/user"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"features",
	user.Module,
)
