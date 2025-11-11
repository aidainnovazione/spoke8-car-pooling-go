package dtos_test

import (
	"testing"
	"time"

	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestVehicleDTO_FromModel_NilModel(t *testing.T) {
	dto := &dtos.VehicleDTO{}
	dto.FromModel(nil)
	if dto.Vehicle != nil {
		t.Errorf("expected Vehicle to be nil when model is nil")
	}
}

func TestVehicleDTO_FromModel_ValidModel(t *testing.T) {
	now := time.Now()
	model := &models.Vehicle{
		Id:           "1",
		Make:         "Toyota",
		Model:        "Corolla",
		Year:         2020,
		Color:        "Blue",
		LicensePlate: "ABC123",
		Type:         models.VehicleType("Sedan"),
		Seats:        5,
		FuelType:     models.FuelType("Petrol"),
		Ac:           true,
		Photo:        "photo_url",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	dto := &dtos.VehicleDTO{}
	dto.FromModel(model)

	if dto.Vehicle == nil {
		t.Fatalf("expected Vehicle to be non-nil")
	}
	if dto.Vehicle.Id != model.Id ||
		dto.Vehicle.Make != model.Make ||
		dto.Vehicle.Model != model.Model ||
		dto.Vehicle.Year != model.Year ||
		dto.Vehicle.Color != model.Color ||
		dto.Vehicle.LicensePlate != model.LicensePlate ||
		dto.Vehicle.Type != string(model.Type) ||
		dto.Vehicle.Seats != model.Seats ||
		dto.Vehicle.FuelType != string(model.FuelType) ||
		dto.Vehicle.Ac != model.Ac ||
		dto.Vehicle.Photo != model.Photo {
		t.Errorf("VehicleDTO fields do not match model fields")
	}
	if !dto.Vehicle.CreatedAt.AsTime().Equal(model.CreatedAt) {
		t.Errorf("CreatedAt does not match")
	}
	if !dto.Vehicle.UpdatedAt.AsTime().Equal(model.UpdatedAt) {
		t.Errorf("UpdatedAt does not match")
	}
}

func TestVehicleDTO_ToModel_NilVehicle(t *testing.T) {
	dto := &dtos.VehicleDTO{}
	model := dto.ToModel()
	if model != nil {
		t.Errorf("expected model to be nil when Vehicle is nil")
	}
}

func TestVehicleDTO_ToModel_ValidVehicle(t *testing.T) {
	now := time.Now()
	pbVehicle := &pb.Vehicle{
		Id:           "2",
		Make:         "Honda",
		Model:        "Civic",
		Year:         2021,
		Color:        "Red",
		LicensePlate: "XYZ789",
		Type:         "SUV",
		Seats:        4,
		FuelType:     "Diesel",
		Ac:           false,
		Photo:        "photo2_url",
		CreatedAt:    timestamppb.New(now),
		UpdatedAt:    timestamppb.New(now),
	}
	dto := &dtos.VehicleDTO{Vehicle: pbVehicle}
	model := dto.ToModel()

	if model == nil {
		t.Fatalf("expected model to be non-nil")
	}
	if model.Id != pbVehicle.Id ||
		model.Make != pbVehicle.Make ||
		model.Model != pbVehicle.Model ||
		model.Year != pbVehicle.Year ||
		model.Color != pbVehicle.Color ||
		model.LicensePlate != pbVehicle.LicensePlate ||
		string(model.Type) != pbVehicle.Type ||
		model.Seats != pbVehicle.Seats ||
		string(model.FuelType) != pbVehicle.FuelType ||
		model.Ac != pbVehicle.Ac ||
		model.Photo != pbVehicle.Photo {
		t.Errorf("Model fields do not match pbVehicle fields")
	}
	if !model.CreatedAt.Equal(pbVehicle.CreatedAt.AsTime()) {
		t.Errorf("CreatedAt does not match")
	}
	if !model.UpdatedAt.Equal(pbVehicle.UpdatedAt.AsTime()) {
		t.Errorf("UpdatedAt does not match")
	}
}
