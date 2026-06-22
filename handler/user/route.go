package user

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/rajanrajac11/go-backend/route"
)

type Route struct {
	controller *Controller
}

func NewRoute(controller *Controller) *Route {
	return &Route{
		controller: controller,
	}
}

func RegisterRoute(
	router *route.Router,
	route *Route,
) {
	huma.Register(
		router.API,
		huma.Operation{
			OperationID: "create-user",
			Method:      "POST",
			Path:        "/users",
			Summary:     "Create User",
			Tags:        []string{"User"},
		},
		route.controller.HandleCreateUser,
	)
}
