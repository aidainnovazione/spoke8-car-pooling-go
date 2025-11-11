package daos_test

import (
	"testing"
	"time"

	"car-pooling-go/internal/repository"

	"github.com/jackc/pgx/v5/pgtype"
)

type mockVehicle struct {
	ID           int64
	Make         string
	Model        string
	Year         int
	Color        string
	LicensePlate string
	Type         string
	Seats        int
	FuelType     string
	Ac           bool
	Photo        []byte
	Username     string
	Tenant       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func TestVehicleDAO_FromModel(t *testing.T) {
	repoModel := &repository.Vehicle{
		ID:           "1",
		Make:         "Toyota",
		Model:        "Corolla",
		Year:         2020,
		Color:        "Red",
		LicensePlate: "ABC123",
		Type:         "Sedan",
		Seats:        4,
		FuelType:     "Petrol",
		Ac:           true,
		Photo:        []byte("photo-data"),
		Username:     "user1",
		Tenant:       "tenant1",
		CreatedAt:    pgtype.Timestamptz{Time: time.Now()},
		UpdatedAt:    pgtype.Timestamptz{Time: time.Now()},
	}
	dao := &repository.VehicleDAO{
		Single: *repoModel,
	}
	vehicle := dao.Single

	if vehicle.ID != repoModel.ID {
		t.Errorf("expected ID %v, got %v", repoModel.ID, vehicle.ID)
	}
	if vehicle.Make != repoModel.Make {
		t.Errorf("expected Make %v, got %v", repoModel.Make, vehicle.Make)
	}
	if vehicle.Model != repoModel.Model {
		t.Errorf("expected Model %v, got %v", repoModel.Model, vehicle.Model)
	}
	if vehicle.Photo == nil || string(vehicle.Photo) != string(repoModel.Photo) {
		t.Errorf("expected Photo %v, got %v", repoModel.Photo, vehicle.Photo)
	}
}

func TestVehicleDAO_ToModel(t *testing.T) {
	dao := &repository.VehicleDAO{
		Single: repository.Vehicle{
			ID:           "2",
			Make:         "Honda",
			Model:        "Civic",
			Year:         2018,
			Color:        "Blue",
			LicensePlate: "XYZ789",
			Type:         "Coupe",
			Seats:        2,
			FuelType:     "Diesel",
			Ac:           false,
			Photo:        []byte("photo-data"),
			Username:     "user2",
			Tenant:       "tenant2",
			CreatedAt:    pgtype.Timestamptz{Time: time.Now()},
			UpdatedAt:    pgtype.Timestamptz{Time: time.Now()},
		},
	}
	vehicle := dao.Single
	model := dao.ToModel()

	if model.Id != vehicle.ID {
		t.Errorf("expected Id %v, got %v", vehicle.ID, model.Id)
	}
	if model.Make != vehicle.Make {
		t.Errorf("expected Make %v, got %v", vehicle.Make, model.Make)
	}
	if model.Photo == "" {
		t.Errorf("expected encoded Photo, got empty string")
	}
}

func TestVehicleDAO_ToModel_EmptyPhoto(t *testing.T) {
	dao := &repository.VehicleDAO{
		Single: repository.Vehicle{
			ID:           "3",
			Make:         "Ford",
			Model:        "Focus",
			Year:         2015,
			Color:        "White",
			LicensePlate: "LMN456",
			Type:         "Hatchback",
			Seats:        5,
			FuelType:     "Hybrid",
			Ac:           true,
			Photo:        []byte(""),
			Username:     "user3",
			Tenant:       "tenant3",
			CreatedAt:    pgtype.Timestamptz{Time: time.Now()},
			UpdatedAt:    pgtype.Timestamptz{Time: time.Now()},
		},
	}

	model := dao.ToModel()
	if model.Photo != "" {
		t.Errorf("expected empty Photo, got %v", model.Photo)
	}
}
func TestVehicleDAO_FromModel_NilModel(t *testing.T) {
	dao := &repository.VehicleDAO{
		Single: repository.Vehicle{},
	}
	vehicle := dao.Single
	if vehicle.ID != "" {
		t.Errorf("expected empty ID, got %v", vehicle.ID)
	}
}

func TestVehicleDAO_FromModel_EmptyFields(t *testing.T) {
	repoModel := &repository.Vehicle{}
	dao := &repository.VehicleDAO{
		Single: *repoModel,
	}
	vehicle := dao.Single
	if vehicle.Make != "" {
		t.Errorf("expected empty Make, got %v", vehicle.Make)
	}
	if len(vehicle.Photo) != 0 {
		t.Errorf("expected empty Photo, got %v", vehicle.Photo)
	}
}

func TestVehicleDAO_ToModel_NilPhoto(t *testing.T) {
	dao := &repository.VehicleDAO{
		Single: repository.Vehicle{
			ID:           "4",
			Make:         "Tesla",
			Model:        "Model S",
			Year:         2022,
			Color:        "Black",
			LicensePlate: "TES123",
			Type:         "Sedan",
			Seats:        5,
			FuelType:     "Electric",
			Ac:           true,
			Photo:        nil,
			Username:     "user4",
			Tenant:       "tenant4",
			CreatedAt:    pgtype.Timestamptz{Time: time.Now()},
			UpdatedAt:    pgtype.Timestamptz{Time: time.Now()},
		},
	}
	model := dao.ToModel()
	if model.Photo != "" {
		t.Errorf("expected empty Photo, got %v", model.Photo)
	}
}

func TestVehicleDAO_ToModel_SpecialCharacters(t *testing.T) {
	dao := &repository.VehicleDAO{
		Single: repository.Vehicle{
			ID:           "5",
			Make:         "BMW",
			Model:        "X5",
			Year:         2021,
			Color:        "Green",
			LicensePlate: "BMW!@#",
			Type:         "SUV",
			Seats:        7,
			FuelType:     "Petrol",
			Ac:           true,
			Photo:        []byte{0x00, 0xFF, 0xFE},
			Username:     "user5",
			Tenant:       "tenant5",
			CreatedAt:    pgtype.Timestamptz{Time: time.Now()},
			UpdatedAt:    pgtype.Timestamptz{Time: time.Now()},
		},
	}
	model := dao.ToModel()
	if model.Photo == "" {
		t.Errorf("expected encoded Photo, got empty string")
	}
}

func TestVehicleDAO_ToModel_ZeroSeats(t *testing.T) {
	dao := &repository.VehicleDAO{
		Single: repository.Vehicle{
			ID:           "6",
			Make:         "Mini",
			Model:        "Cooper",
			Year:         2019,
			Color:        "Yellow",
			LicensePlate: "MIN789",
			Type:         "Hatchback",
			Seats:        0,
			FuelType:     "Petrol",
			Ac:           false,
			Photo:        []byte("photo-data"),
			Username:     "user6",
			Tenant:       "tenant6",
			CreatedAt:    pgtype.Timestamptz{Time: time.Now()},
			UpdatedAt:    pgtype.Timestamptz{Time: time.Now()},
		},
	}
	model := dao.ToModel()
	if model.Seats != 0 {
		t.Errorf("expected Seats 0, got %v", model.Seats)
	}
}
