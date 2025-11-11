package dtos_test

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func validPayload() *pb.AddVehicleRequest {
	return &pb.AddVehicleRequest{
		Make:         "Toyota",
		Model:        "Corolla",
		Year:         2020,
		Color:        "Blue",
		LicensePlate: "ABC123",
		Type:         "CAR",
		Seats:        5,
		FuelType:     "PETROL",
		Ac:           true,
		Photo:        "photo.jpg",
	}
}

func validModel() *models.Vehicle {
	return &models.Vehicle{
		Make:         "Toyota",
		Model:        "Corolla",
		Year:         2020,
		Color:        "Blue",
		LicensePlate: "ABC123",
		Type:         models.VehicleType("CAR"),
		Seats:        5,
		FuelType:     models.FuelType("PETROL"),
		Ac:           true,
		Photo:        "photo.jpg",
	}
}

func TestVehicleFromModel_NilModel(t *testing.T) {
	dto := &dtos.AddVehicleRequestDTO{}
	dto.FromModel(nil)
	if dto.AddVehicleRequest != nil {
		t.Error("Expected nil payload when model is nil")
	}
}

func TestVehicleFromModel_ValidModel(t *testing.T) {
	dto := &dtos.AddVehicleRequestDTO{}
	dto.FromModel(validModel())
	payload := dto.AddVehicleRequest
	if payload == nil || payload.Make != "Toyota" || payload.Type != "CAR" {
		t.Error("FromModel did not map fields correctly")
	}
}

func TestVehicleToModel_NilPayload(t *testing.T) {
	dto := &dtos.AddVehicleRequestDTO{}
	if dto.ToModel() != nil {
		t.Error("Expected nil model when payload is nil")
	}
}

func TestVehicleToModel_ValidPayload(t *testing.T) {
	dto := &dtos.AddVehicleRequestDTO{AddVehicleRequest: validPayload()}
	model := dto.ToModel()
	if model == nil || model.Make != "Toyota" || string(model.Type) != "CAR" {
		t.Error("ToModel did not map fields correctly")
	}
}

func TestVehicleValidate_AllFieldsValid(t *testing.T) {
	dto := &dtos.AddVehicleRequestDTO{AddVehicleRequest: validPayload()}
	if err := dto.Validate(); err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestVehicleValidate_MissingMake(t *testing.T) {
	payload := validPayload()
	payload.Make = ""
	dto := &dtos.AddVehicleRequestDTO{AddVehicleRequest: payload}
	err := dto.Validate()
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument for missing make")
	}
}

func TestVehicleValidate_MissingModel(t *testing.T) {
	payload := validPayload()
	payload.Model = ""
	dto := &dtos.AddVehicleRequestDTO{AddVehicleRequest: payload}
	err := dto.Validate()
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument for missing model")
	}
}

func TestVehicleValidate_MissingLicensePlate(t *testing.T) {
	payload := validPayload()
	payload.LicensePlate = ""
	dto := &dtos.AddVehicleRequestDTO{AddVehicleRequest: payload}
	err := dto.Validate()
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument for missing license plate")
	}
}

func TestVehicleValidate_MissingType(t *testing.T) {
	payload := validPayload()
	payload.Type = ""
	dto := &dtos.AddVehicleRequestDTO{AddVehicleRequest: payload}
	err := dto.Validate()
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument for missing type")
	}
}

func TestVehicleValidate_MissingFuelType(t *testing.T) {
	payload := validPayload()
	payload.FuelType = ""
	dto := &dtos.AddVehicleRequestDTO{AddVehicleRequest: payload}
	err := dto.Validate()
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument for missing fuel type")
	}
}

func TestVehicleValidate_InvalidType(t *testing.T) {
	payload := validPayload()
	payload.Type = "BIKE"
	dto := &dtos.AddVehicleRequestDTO{AddVehicleRequest: payload}
	err := dto.Validate()
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument for invalid type")
	}
}

func TestVehicleValidate_InvalidFuelType(t *testing.T) {
	payload := validPayload()
	payload.FuelType = "WATER"
	dto := &dtos.AddVehicleRequestDTO{AddVehicleRequest: payload}
	err := dto.Validate()
	if status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument for invalid fuel type")
	}
}
