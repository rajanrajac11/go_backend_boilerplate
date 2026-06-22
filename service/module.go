package service

import (
	"github.com/rajanrajac11/go-backend/service/appointment"
	"go.uber.org/fx"
)

var Module = fx.Options(
	appointment.Module,
)
