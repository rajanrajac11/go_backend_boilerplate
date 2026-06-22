package appointment

import (
	"context"

	"github.com/rajanrajac11/go-backend/model"
	"github.com/rajanrajac11/go-backend/repository"
)

type Service struct {
	repo *repository.AppointmentRepository
}

func NewService(
	repo *repository.AppointmentRepository,
) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) CreateAppointment(
	ctx context.Context,
	m *model.Appointment,
) (*model.Appointment, error) {

	return s.repo.Create(ctx, m)
}
