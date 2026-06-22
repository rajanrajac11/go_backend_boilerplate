package handler

import (
	"github.com/rajanrajac11/go-backend/handler/health"
	"github.com/rajanrajac11/go-backend/handler/user"
	"go.uber.org/fx"
)

var Module = fx.Options(
	health.Module,
	user.Module,
)
