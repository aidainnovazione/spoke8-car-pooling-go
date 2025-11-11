package daos_test

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/repository"
	"car-pooling-go/internal/repository/jsonb"
	"fmt"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestTripSearchDAO_ToModel_Basic(t *testing.T) {
	now := time.Now()
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID:             "1",
			FromLat:        45.0,
			FromLon:        9.0,
			ToLat:          46.0,
			ToLon:          10.0,
			DepartureDate:  pgtype.Timestamptz{Time: time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC), Valid: true},
			ArrivalDate:    pgtype.Timestamptz{Time: time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC), Valid: true},
			Status:         string(models.CANCELLED),
			AvailableSeats: 3,
			RemainingSeats: 2,
			Price:          pgtype.Numeric{Int: big.NewInt(1550), Exp: -2, Valid: true},
			IntermediateStops: []jsonb.Stop{
				{
					Location:          jsonb.Location{Lat: 45.5, Lon: 9.5},
					ArrivalDateTime:   1717238400,
					ArrivalDelay:      5,
					DepartureDateTime: 1717238500,
					DepartureDelay:    3,
					StopSequence:      1,
				},
			},
			Vehicle: repository.Vehicle{
				ID:           "10",
				Make:         "Toyota",
				Model:        "Corolla",
				Year:         2020,
				Color:        "Blue",
				LicensePlate: "ABC123",
				Type:         string(models.CAR),
				Seats:        5,
				FuelType:     string(models.PETROL),
				Ac:           true,
				Photo:        []byte("photo-url"),
				Username:     "driver1",
				Tenant:       "tenant1",
				CreatedAt:    pgtype.Timestamptz{Time: now, Valid: true},
				UpdatedAt:    pgtype.Timestamptz{Time: now, Valid: true},
			},
			MatchedFromStop: 1,
			MatchedToStop:   2,
			Rules: jsonb.Rules{
				"IsSmokeAllowed", "IsPetAllowed",
			},
			DriverUsername: "driver1",
			Tenant:         "tenant1",
			CreatedAt:      pgtype.Timestamptz{Time: now, Valid: true},
			UpdatedAt:      pgtype.Timestamptz{Time: now, Valid: true},
		},
	}

	model := dao.ToModel()

	if model.Id != "1" {
		t.Errorf("expected Id 1, got %s", model.Id)
	}
	if model.From.Lat != 45.0 || model.From.Lon != 9.0 {
		t.Errorf("unexpected From location: %+v", model.From)
	}
	if model.To.Lat != 46.0 || model.To.Lon != 10.0 {
		t.Errorf("unexpected To location: %+v", model.To)
	}
	if model.Price != 15.5 {
		t.Errorf("expected Price 15.5, got %f", model.Price)
	}
	if len(model.IntermediateStops) != 1 {
		t.Errorf("expected 1 intermediate stop, got %d", len(model.IntermediateStops))
	}
	if model.Vehicle.Make != "Toyota" {
		t.Errorf("expected Vehicle Make Toyota, got %s", model.Vehicle.Make)
	}
	if model.Vehicle.Model != "Corolla" {
		t.Errorf("expected Vehicle Model Corolla, got %s", model.Vehicle.Model)
	}
	if model.Vehicle.Year != 2020 {
		t.Errorf("expected Vehicle Year 2020, got %d", model.Vehicle.Year)
	}
	if model.Vehicle.Color != "Blue" {
		t.Errorf("expected Vehicle Color Blue, got %s", model.Vehicle.Color)
	}
	if model.Vehicle.LicensePlate != "ABC123" {
		t.Errorf("expected Vehicle LicensePlate ABC123, got %s", model.Vehicle.LicensePlate)
	}
	if model.Vehicle.Type != "CAR" {
		t.Errorf("expected Vehicle Type CAR, got %s", model.Vehicle.Type)
	}
	if model.Vehicle.Seats != 5 {
		t.Errorf("expected Vehicle Seats 5, got %d", model.Vehicle.Seats)
	}
	if model.Vehicle.FuelType != "PETROL" {
		t.Errorf("expected Vehicle FuelType PETROL, got %s", model.Vehicle.FuelType)
	}
	if model.Vehicle.Ac != true {
		t.Errorf("expected Vehicle Ac true, got %v", model.Vehicle.Ac)
	}
	if model.Vehicle.Photo != "cGhvdG8tdXJs" {
		t.Errorf("expected Vehicle encoded Photo 'cGhvdG8tdXJs', got %s", model.Vehicle.Photo)
	}
	if model.Vehicle.Username != "driver1" {
		t.Errorf("expected Vehicle Username driver1, got %s", model.Vehicle.Username)
	}
	if model.Vehicle.UpdatedAt != now {
		t.Errorf("expected Vehicle UpdatedAt %v, got %v", now, model.Vehicle.UpdatedAt)
	}
	if model.Vehicle.CreatedAt != now {
		t.Errorf("expected Vehicle CreatedAt %v, got %v", now, model.Vehicle.CreatedAt)
	}
	if !slices.Contains(model.Rules, "IsSmokeAllowed") {
		t.Errorf("expected IsSmokeAllowed in Rules array, got %v", model.Rules)
	}
	if !slices.Contains(model.Rules, "IsPetAllowed") {
		t.Errorf("expected IsPetAllowed in Rules array, got %v", model.Rules)
	}
	if model.Driver != "driver1" {
		t.Errorf("expected Driver driver1, got %s", model.Driver)
	}
	if model.Tenant != "tenant1" {
		t.Errorf("expected Tenant tenant1, got %s", model.Tenant)
	}
}

func TestTripSearchDAO_ToModel_PriceError(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID:    "2",
			Price: pgtype.Numeric{Int: big.NewInt(20), Valid: true},
		},
	}
	model := dao.ToModel()
	if model.Price != 20 {
		t.Errorf("expected Price 20, got %f", model.Price)
	}
}

func TestTripSearchDAO_ToModel_EmptyStops(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID:                "3",
			IntermediateStops: []jsonb.Stop{},
		},
	}
	model := dao.ToModel()
	if len(model.IntermediateStops) != 0 {
		t.Errorf("expected 0 intermediate stops, got %d", len(model.IntermediateStops))
	}
}

func TestTripSearchDAO_ToModel_InvalidPrice(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID:    "4",
			Price: pgtype.Numeric{Valid: false},
		},
	}
	model := dao.ToModel()
	if model.Price != 0 {
		t.Errorf("expected Price 0 for invalid price, got %f", model.Price)
	}
}

func TestTripSearchDAO_ToModel_NoVehicle(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID:      "5",
			Vehicle: repository.Vehicle{},
		},
	}
	model := dao.ToModel()
	if model.Vehicle.Make != "" {
		t.Errorf("expected empty Vehicle Make, got %s", model.Vehicle.Make)
	}
}

func TestTripSearchDAO_ToModel_StatusActive(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID:     "6",
			Status: "ACTIVE",
		},
	}
	model := dao.ToModel()
	if model.Status != "ACTIVE" {
		t.Errorf("expected Status ACTIVE, got %s", model.Status)
	}
}

func TestTripSearchDAO_ToModel_MatchedStops(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID:              "7",
			MatchedFromStop: 2,
			MatchedToStop:   3,
		},
	}
	model := dao.ToModel()
	if model.MatchedFromStop != 2 || model.MatchedToStop != 3 {
		t.Errorf("unexpected matched stops: from %d to %d", model.MatchedFromStop, model.MatchedToStop)
	}
}

func TestTripSearchDAO_ToModel_AllFieldsZero(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{},
	}
	model := dao.ToModel()
	if model.Id != "" {
		t.Errorf("expected empty Id, got %s", model.Id)
	}
	if model.Price != 0 {
		t.Errorf("expected Price 0, got %f", model.Price)
	}
	if len(model.IntermediateStops) != 0 {
		t.Errorf("expected 0 intermediate stops, got %d", len(model.IntermediateStops))
	}
}
func TestTripSearchDAO_ToModel_NegativeSeats(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID:             "8",
			AvailableSeats: -1,
			RemainingSeats: -2,
		},
	}
	model := dao.ToModel()
	if model.AvailableSeats != -1 {
		t.Errorf("expected AvailableSeats -1, got %d", model.AvailableSeats)
	}
	if model.RemainingSeats != -2 {
		t.Errorf("expected RemainingSeats -2, got %d", model.RemainingSeats)
	}
}

func TestTripSearchDAO_ToModel_ZeroDates(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID:            "9",
			DepartureDate: pgtype.Timestamptz{Valid: false},
			ArrivalDate:   pgtype.Timestamptz{Valid: false},
		},
	}
	model := dao.ToModel()
	if !model.DepartureDate.IsZero() {
		t.Errorf("expected zero DepartureDate, got %v", model.DepartureDate)
	}
	if !model.ArrivalDate.IsZero() {
		t.Errorf("expected zero ArrivalDate, got %v", model.ArrivalDate)
	}
}

func TestTripSearchDAO_ToModel_LongStopsList(t *testing.T) {
	stops := make([]jsonb.Stop, 10)
	for i := range stops {
		stops[i] = jsonb.Stop{
			Location:          jsonb.Location{Lat: float64(i), Lon: float64(i), DisplayName: fmt.Sprintf("Stop %d", i)},
			ArrivalDateTime:   uint64(1717238400 + i),
			DepartureDateTime: uint64(1717238500 + i),
			StopSequence:      i,
		}
	}
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID:                "10",
			IntermediateStops: stops,
		},
	}
	model := dao.ToModel()
	if len(model.IntermediateStops) != 10 {
		t.Errorf("expected 10 intermediate stops, got %d", len(model.IntermediateStops))
	}
}

func TestTripSearchDAO_ToModel_VehiclePhotoNil(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID: "11",
			Vehicle: repository.Vehicle{
				ID:    "20",
				Photo: nil,
			},
		},
	}
	model := dao.ToModel()
	if model.Vehicle.Photo != "" {
		t.Errorf("expected Vehicle Photo nil, got %v", model.Vehicle.Photo)
	}
}

func TestTripSearchDAO_ToModel_SmokeAndPetAllowed(t *testing.T) {
	dao := &repository.TripSearchDAO{
		Single: repository.SearchTripsRow{
			ID: "12",
			Rules: jsonb.Rules{
				"IsSmokeAllowed", "IsPetAllowed",
			},
		},
	}
	model := dao.ToModel()
	if !slices.Contains(model.Rules, "IsSmokeAllowed") {
		t.Errorf("expected IsSmokeAllowed in Rules array, got %v", model.Rules)
	}
	if !slices.Contains(model.Rules, "IsPetAllowed") {
		t.Errorf("expected IsPetAllowed in Rules array, got %v", model.Rules)
	}
}
