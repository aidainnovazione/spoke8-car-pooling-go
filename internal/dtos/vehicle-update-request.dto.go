package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"slices"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type VehicleTypeEnumDTO string
type UpdateVehicleRequestDTO struct {
	*pb.UpdateVehicleRequest
}

func (t *UpdateVehicleRequestDTO) FromModel(model *models.Vehicle) {
	if model == nil {
		return
	}

	vehicleType := string(model.Type)
	fuelType := string(model.FuelType)

	// create vehicle dto
	t.UpdateVehicleRequest = &pb.UpdateVehicleRequest{
		Id:           model.Id,
		Make:         &model.Make,
		Model:        &model.Model,
		Year:         &model.Year,
		Color:        &model.Color,
		LicensePlate: &model.LicensePlate,
		Type:         &vehicleType,
		Seats:        &model.Seats,
		FuelType:     &fuelType,
		Ac:           &model.Ac,
		Photo:        &model.Photo,
	}
}

func (t *UpdateVehicleRequestDTO) ToModel(vehicle models.Vehicle) *models.Vehicle {
	if t.UpdateVehicleRequest == nil {
		return nil
	}

	updates := t.UpdateVehicleRequest

	vehicleToUpdate := vehicle
	if updates.Make != nil {
		vehicleToUpdate.Make = *updates.Make
	}
	if updates.Model != nil {
		vehicleToUpdate.Model = *updates.Model
	}
	if updates.Year != nil {
		vehicleToUpdate.Year = *updates.Year
	}
	if updates.Color != nil {
		vehicleToUpdate.Color = *updates.Color
	}
	if updates.LicensePlate != nil {
		vehicleToUpdate.LicensePlate = *updates.LicensePlate
	}
	if updates.Type != nil {
		vehicleToUpdate.Type = models.VehicleType(*updates.Type)
	}
	if updates.Seats != nil {
		vehicleToUpdate.Seats = *updates.Seats
	}
	if updates.FuelType != nil {
		vehicleToUpdate.FuelType = models.FuelType(*updates.FuelType)
	}
	if updates.Ac != nil {
		vehicleToUpdate.Ac = *updates.Ac
	}
	if updates.Photo != nil {
		vehicleToUpdate.Photo = *updates.Photo
	}

	// create vehicle model
	return &vehicleToUpdate
}

func (t *UpdateVehicleRequestDTO) Validate() error {
	// check required fields
	if t.UpdateVehicleRequest == nil {
		return status.Error(codes.InvalidArgument, "vehicle body is missing or invalid")
	}
	if t.UpdateVehicleRequest.Id == "" {
		return status.Error(codes.InvalidArgument, "vehicle fields 'id' is missing")
	}

	// check input values
	if t.UpdateVehicleRequest.Type != nil {
		vehicleType := *t.UpdateVehicleRequest.Type
		allowedVehicleTypes := []string{"CAR", "VAN", "SUV"}
		if !slices.Contains(allowedVehicleTypes, vehicleType) {
			return status.Errorf(codes.InvalidArgument, "vehicle field 'type' is invalid (allowed values: %v)", allowedVehicleTypes)
		}
	}

	if t.UpdateVehicleRequest.FuelType != nil {
		fuelType := *t.UpdateVehicleRequest.FuelType
		allowedFuelTypes := []string{"PETROL", "DIESEL", "ELECTRIC", "HYBRID", "LPG"}
		if !slices.Contains(allowedFuelTypes, fuelType) {
			return status.Errorf(codes.InvalidArgument, "vehicle field 'fuelType' is invalid (allowed values: %v)", allowedFuelTypes)
		}
	}

	return nil
}
