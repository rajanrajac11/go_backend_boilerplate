package appointment

import "go.uber.org/fx"

var Module = fx.Module(
	"appointment_service",

	fx.Provide(
		NewService,
	),
)
