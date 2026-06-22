package appointment

import "github.com/rajanrajac11/go-backend/model"

type AppointmentCreateRequest struct {
	Title string `json:"title"`
}

func (r AppointmentCreateRequest) ToModel() *model.Appointment {
	return &model.Appointment{
		Title: r.Title,
	}
}

type AppointmentCreateResponse struct {
	Message string `json:"message"`
	ID      string `json:"id"`
}
