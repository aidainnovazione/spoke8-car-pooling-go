package dtos_test

import (
	"testing"

	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func strPtr(s string) *string { return &s }

func TestVehicleUpdateRequestDTO_FromModel_ToModel(t *testing.T) {
	vehicle := &models.Vehicle{
		Id:           "veh-1",
		Make:         "Toyota",
		Model:        "Corolla",
		Year:         2020,
		Color:        "Blue",
		LicensePlate: "AB123CD",
		Type:         models.VehicleType("CAR"),
		Seats:        5,
		FuelType:     models.FuelType("PETROL"),
		Ac:           true,
		Photo:        "photo.png",
	}
	dto := &dtos.UpdateVehicleRequestDTO{}
	dto.FromModel(vehicle)
	if dto.UpdateVehicleRequest == nil || dto.UpdateVehicleRequest.Id != vehicle.Id {
		t.Errorf("FromModel failed: payload nil or Id mismatch")
	}
	model := dto.ToModel(models.Vehicle{
		Id: vehicle.Id,
	})
	if model.Id != vehicle.Id {
		t.Errorf("ToModel failed: Id, expected %v, got %v", vehicle.Id, model.Id)
	}
}

func TestVehicleUpdateRequestDTO_ToModel_Fields(t *testing.T) {
	make := "Honda"
	modelName := "Civic"
	year := int32(2018)
	color := "Red"
	plate := "XYZ987"
	vehicleType := "SUV"
	seats := int32(7)
	fuel := "DIESEL"
	ac := false
	photo := "car.jpg"
	payload := &pb.UpdateVehicleRequest{
		Id:           "veh-2",
		Make:         &make,
		Model:        &modelName,
		Year:         &year,
		Color:        &color,
		LicensePlate: &plate,
		Type:         &vehicleType,
		Seats:        &seats,
		FuelType:     &fuel,
		Ac:           &ac,
		Photo:        &photo,
	}
	dto := &dtos.UpdateVehicleRequestDTO{UpdateVehicleRequest: payload}
	result := dto.ToModel(models.Vehicle{})
	if result == nil || result.Make != "Honda" || result.Model != "Civic" || result.Year != 2018 ||
		result.Color != "Red" || result.LicensePlate != "XYZ987" || result.Type != models.VehicleType("SUV") ||
		result.Seats != 7 || result.FuelType != models.FuelType("DIESEL") || result.Ac != false || result.Photo != "car.jpg" {
		t.Errorf("ToModel field mapping failed")
	}
}

func TestVehicleUpdateRequestDTO_Validate(t *testing.T) {
	vehicleType := "CAR"
	fuelType := "PETROL"
	payload := &pb.UpdateVehicleRequest{
		Id:       "veh-123",
		Type:     &vehicleType,
		FuelType: &fuelType,
	}
	dto := &dtos.UpdateVehicleRequestDTO{UpdateVehicleRequest: payload}
	if err := dto.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestVehicleUpdateRequestDTO_Validate_Errors(t *testing.T) {
	tests := []struct {
		name    string
		payload *pb.UpdateVehicleRequest
		wantErr codes.Code
	}{
		{"missing id", &pb.UpdateVehicleRequest{}, codes.InvalidArgument},
		{"invalid type", &pb.UpdateVehicleRequest{Id: "veh-1", Type: strPtr("TRUCK")}, codes.InvalidArgument},
		{"invalid fuel type", &pb.UpdateVehicleRequest{Id: "veh-1", FuelType: strPtr("NUCLEAR")}, codes.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := &dtos.UpdateVehicleRequestDTO{UpdateVehicleRequest: tt.payload}
			err := dto.Validate()
			if err == nil {
				t.Errorf("expected error but got nil")
				return
			}
			st, _ := status.FromError(err)
			if st.Code() != tt.wantErr {
				t.Errorf("expected error code=%v, got %v", tt.wantErr, st.Code())
			}
		})
	}
}

func TestVehicleUpdateRequestDTO_Validate_MissingFields(t *testing.T) {
	tests := []struct {
		name    string
		payload *pb.UpdateVehicleRequest
	}{
		{"MissingMake", &pb.UpdateVehicleRequest{Id: "1", Model: strPtr("Corolla"), LicensePlate: strPtr("ABC123"), Type: strPtr("CAR"), FuelType: strPtr("PETROL")}},
		{"MissingModel", &pb.UpdateVehicleRequest{Id: "1", Make: strPtr("Toyota"), LicensePlate: strPtr("ABC123"), Type: strPtr("CAR"), FuelType: strPtr("PETROL")}},
		{"MissingLicensePlate", &pb.UpdateVehicleRequest{Id: "1", Make: strPtr("Toyota"), Model: strPtr("Corolla"), Type: strPtr("CAR"), FuelType: strPtr("PETROL")}},
		{"MissingType", &pb.UpdateVehicleRequest{Id: "1", Make: strPtr("Toyota"), Model: strPtr("Corolla"), LicensePlate: strPtr("ABC123"), FuelType: strPtr("PETROL")}},
		{"MissingFuelType", &pb.UpdateVehicleRequest{Id: "1", Make: strPtr("Toyota"), Model: strPtr("Corolla"), LicensePlate: strPtr("ABC123"), Type: strPtr("CAR")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := &dtos.UpdateVehicleRequestDTO{UpdateVehicleRequest: tt.payload}
			_ = dto.Validate() // Should not panic or error for missing optional fields
		})
	}
}
