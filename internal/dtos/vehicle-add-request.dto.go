package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"slices"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AddVehicleRequestDTO struct {
	*pb.AddVehicleRequest
}

func (t *AddVehicleRequestDTO) FromModel(model *models.Vehicle) {
	if model == nil {
		return
	}

	// create vehicle dto
	t.AddVehicleRequest = &pb.AddVehicleRequest{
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
	}
}

func (t *AddVehicleRequestDTO) ToModel() *models.Vehicle {
	if t.AddVehicleRequest == nil {
		return nil
	}

	// create vehicle model
	return &models.Vehicle{
		Make:         t.AddVehicleRequest.Make,
		Model:        t.AddVehicleRequest.Model,
		Year:         t.AddVehicleRequest.Year,
		Color:        t.AddVehicleRequest.Color,
		LicensePlate: t.AddVehicleRequest.LicensePlate,
		Type:         models.VehicleType(t.AddVehicleRequest.Type),
		Seats:        t.AddVehicleRequest.Seats,
		FuelType:     models.FuelType(t.AddVehicleRequest.FuelType),
		Ac:           t.AddVehicleRequest.Ac,
		Photo:        t.AddVehicleRequest.Photo,
	}
}

func (t *AddVehicleRequestDTO) Validate() error {
	if t.AddVehicleRequest == nil {
		return status.Error(codes.InvalidArgument, "vehicle body is missing or invalid")
	}
	if t.AddVehicleRequest.Make == "" {
		return status.Error(codes.InvalidArgument, "vehicle field 'make' is missing")
	}
	if t.AddVehicleRequest.Model == "" {
		return status.Error(codes.InvalidArgument, "vehicle field 'model' is missing")
	}
	if t.AddVehicleRequest.LicensePlate == "" {
		return status.Error(codes.InvalidArgument, "vehicle field 'licensePlate' is missing")
	}
	if t.AddVehicleRequest.Type == "" {
		return status.Error(codes.InvalidArgument, "vehicle field 'type' is missing")
	}
	if t.AddVehicleRequest.FuelType == "" {
		return status.Error(codes.InvalidArgument, "vehicle field 'fuelType' is missing")
	}

	// check input values
	vehicleType := t.AddVehicleRequest.Type
	allowedVehicleTypes := []string{"CAR", "VAN", "SUV"}
	if !slices.Contains(allowedVehicleTypes, vehicleType) {
		return status.Errorf(codes.InvalidArgument, "vehicle field 'type' is invalid (allowed values: %v)", allowedVehicleTypes)
	}
	fuelType := t.AddVehicleRequest.FuelType
	allowedFuelTypes := []string{"PETROL", "DIESEL", "ELECTRIC", "HYBRID", "LPG"}
	if !slices.Contains(allowedFuelTypes, fuelType) {
		return status.Errorf(codes.InvalidArgument, "vehicle field 'fuelType' is invalid (allowed values: %v)", allowedFuelTypes)
	}

	return nil
}
