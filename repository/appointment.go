package repository

import (
	"context"

	"github.com/rajanrajac11/go-backend/model"
	"gorm.io/gorm"
)

type AppointmentRepository struct {
	db *gorm.DB
}

func NewAppointmentRepository(
	db *gorm.DB,
) *AppointmentRepository {
	return &AppointmentRepository{
		db: db,
	}
}

func (r *AppointmentRepository) Create(
	ctx context.Context,
	m *model.Appointment,
) (*model.Appointment, error) {

	err := r.db.WithContext(ctx).
		Create(m).Error

	if err != nil {
		return nil, err
	}

	return m, nil
}
