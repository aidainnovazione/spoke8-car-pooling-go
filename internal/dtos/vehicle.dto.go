package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type VehicleDTO struct {
	*pb.Vehicle
}

func (t *VehicleDTO) FromModel(model *models.Vehicle) {
	if model == nil {
		return
	}

	// create vehicle dto
	t.Vehicle = &pb.Vehicle{
		Id:           model.Id,
		Make:         model.Make,
		Model:        model.Model,
		Year:         model.Year,
		Color:        model.Color,
		LicensePlate: model.LicensePlate,
		Type:         string(model.Type),
		Seats:        model.Seats,
		FuelType:     string(model.FuelType),
		Ac:           model.Ac,
		Photo:        model.Photo,

		UpdatedAt: timestamppb.New(model.UpdatedAt),
		CreatedAt: timestamppb.New(model.CreatedAt),
	}
}

func (t *VehicleDTO) ToModel() *models.Vehicle {
	if t.Vehicle == nil {
		return nil
	}

	// create vehicle model
	return &models.Vehicle{
		Id:           t.Vehicle.Id,
		Make:         t.Vehicle.Make,
		Model:        t.Vehicle.Model,
		Year:         t.Vehicle.Year,
		Color:        t.Vehicle.Color,
		LicensePlate: t.Vehicle.LicensePlate,
		Type:         models.VehicleType(t.Vehicle.Type),
		Seats:        t.Vehicle.Seats,
		FuelType:     models.FuelType(t.Vehicle.FuelType),
		Ac:           t.Vehicle.Ac,
		Photo:        t.Vehicle.Photo,

		CreatedAt: t.Vehicle.CreatedAt.AsTime(),
		UpdatedAt: t.Vehicle.UpdatedAt.AsTime(),
	}
}
