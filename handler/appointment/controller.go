package appointment

import (
	"context"

	"github.com/rajanrajac11/go-backend/common"
	"github.com/rajanrajac11/go-backend/packages/pkg/framework"
	"github.com/rajanrajac11/go-backend/service/appointment"
)

type Controller struct {
	service *appointment.Service
	env     *framework.Env
	logger  framework.Logger
}

func NewController(
	service *appointment.Service,
	env *framework.Env,
	logger framework.Logger,
) *Controller {
	return &Controller{
		service: service,
		env:     env,
		logger:  logger,
	}
}

func (c *Controller) HandleCreateAppointment(
	ctx context.Context,
	input *common.Request[AppointmentCreateRequest],
) (*common.Response[AppointmentCreateResponse], error) {

	m := input.Body.ToModel()
	m, err := c.service.CreateAppointment(ctx, m)

	if err != nil {
		return nil, err
	}

	return &common.Response[AppointmentCreateResponse]{
		Body: AppointmentCreateResponse{
			Message: "Appointment created successfully",
			ID:      m.ID,
		},
	}, nil
}
