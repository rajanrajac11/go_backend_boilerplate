package health

import (
	"context"
	"time"

	"github.com/rajanrajac11/go-backend/common"
)

type Controller struct{}

func NewController() *Controller {
	return &Controller{}
}

func (c *Controller) Health(
	ctx context.Context,
	input *common.EmptyRequest,
) (*common.Response[HealthResponse], error) {

	return &common.Response[HealthResponse]{
		Body: HealthResponse{
			Status:    "ok",
			Service:   "go-backend-boilerplate",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
		},
	}, nil
}
