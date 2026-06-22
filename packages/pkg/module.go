package pkg

import (
	"github.com/rajanrajac11/go-backend/packages/pkg/framework"
	"go.uber.org/fx"
)

var Module = fx.Module("pkg",
	framework.Module,
)
