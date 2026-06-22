package handler

import (
	"github.com/rajanrajac11/go-backend/handler/appointment"
	"go.uber.org/fx"
)

var Module = fx.Options(
	appointment.Module,
)
