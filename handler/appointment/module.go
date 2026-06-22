package appointment

import "go.uber.org/fx"

var Module = fx.Module(
	"appointment_handler",

	fx.Provide(
		NewController,
		NewRoute,
	),

	fx.Invoke(
		RegisterRoute,
	),
)
