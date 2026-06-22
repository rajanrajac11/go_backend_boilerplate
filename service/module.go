package service

import (
	"github.com/rajanrajac11/go-backend/service/user"
	"go.uber.org/fx"
)

var Module = fx.Options(
	user.Module,
)
