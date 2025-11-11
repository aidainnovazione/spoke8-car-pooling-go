package daos_test

import (
	"car-pooling-go/internal/repository"
	"car-pooling-go/internal/repository/jsonb"
	"fmt"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestTripDAO_ToModel_BasicConversion(t *testing.T) {
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:             "1",
			FromLat:        10.0,
			FromLon:        20.0,
			ToLat:          30.0,
			ToLon:          40.0,
			DepartureDate:  pgtype.Timestamptz{Time: time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)},
			ArrivalDate:    pgtype.Timestamptz{Time: time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)},
			Status:         "CANCELLED",
			AvailableSeats: 3,
			Price:          pgtype.Numeric{Int: big.NewInt(1550), Exp: -2, Valid: true},
			IntermediateStops: []jsonb.Stop{
				{
					Location:          jsonb.Location{Lat: 11.0, Lon: 21.0},
					ArrivalDateTime:   uint64(time.Date(2024, 6, 1, 11, 0, 0, 0, time.UTC).Unix()),
					DepartureDateTime: uint64(time.Date(2024, 6, 1, 11, 30, 0, 0, time.UTC).Unix()),
					ArrivalDelay:      5,
					DepartureDelay:    10,
					StopSequence:      1,
				},
			},
			Rules: jsonb.Rules{
				"IsSmokeAllowed", "IsPetAllowed",
			},
			VehicleID: "100",
			CreatedAt: pgtype.Timestamptz{Time: time.Now()},
			UpdatedAt: pgtype.Timestamptz{Time: time.Now()},
		},
	}

	model := dao.ToModel()

	if model.Id != dao.ID {
		t.Errorf("expected Id %s, got %s", dao.ID, model.Id)
	}
	if model.From.Lat != dao.FromLat || model.From.Lon != dao.FromLon {
		t.Errorf("expected From location (%f,%f), got (%f,%f)", dao.FromLat, dao.FromLon, model.From.Lat, model.From.Lon)
	}
	if model.Price != 15.5 {
		t.Errorf("expected Price 15.5, got %f", model.Price)
	}
	if len(model.IntermediateStops) != 1 {
		t.Errorf("expected 1 intermediate stop, got %d", len(model.IntermediateStops))
	}
	if model.IntermediateStops[0].Location.Lat != 11.0 {
		t.Errorf("expected stop Lat 11.0, got %f", model.IntermediateStops[0].Location.Lat)
	}
	if !slices.Contains(model.Rules, "IsSmokeAllowed") {
		t.Errorf("expected IsSmokeAllowed in Rules array, got %v", model.Rules)
	}
	if model.Vehicle == nil || model.Vehicle.Id != "100" {
		t.Errorf("expected Vehicle Id 100, got %v", model.Vehicle.Id)
	}
}

func TestTripDAO_ToModel_PriceError(t *testing.T) {
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:                "2",
			Price:             pgtype.Numeric{Int: big.NewInt(0), Exp: -2, Valid: true},
			IntermediateStops: []jsonb.Stop{},
		},
	}
	model := dao.ToModel()
	if model.Price != 0 {
		t.Errorf("expected Price 0 on error, got %f", model.Price)
	}
}

func TestTripDAO_ToModel_EmptyStops(t *testing.T) {
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:                "3",
			IntermediateStops: []jsonb.Stop{},
		},
	}
	model := dao.ToModel()
	if len(model.IntermediateStops) != 0 {
		t.Errorf("expected 0 intermediate stops, got %d", len(model.IntermediateStops))
	}
}
func TestTripDAO_ToModel_InvalidPrice(t *testing.T) {
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:    "4",
			Price: pgtype.Numeric{Valid: false},
		},
	}
	model := dao.ToModel()
	if model.Price != 0 {
		t.Errorf("expected Price 0 for invalid price, got %f", model.Price)
	}
}

func TestTripDAO_ToModel_MultipleStops(t *testing.T) {
	stops := []jsonb.Stop{
		{
			Location:          jsonb.Location{Lat: 12.0, Lon: 22.0},
			ArrivalDateTime:   uint64(time.Date(2024, 6, 1, 13, 0, 0, 0, time.UTC).Unix()),
			DepartureDateTime: uint64(time.Date(2024, 6, 1, 13, 30, 0, 0, time.UTC).Unix()),
			ArrivalDelay:      0,
			DepartureDelay:    0,
			StopSequence:      1,
		},
		{
			Location:          jsonb.Location{Lat: 13.0, Lon: 23.0},
			ArrivalDateTime:   uint64(time.Date(2024, 6, 1, 14, 0, 0, 0, time.UTC).Unix()),
			DepartureDateTime: uint64(time.Date(2024, 6, 1, 14, 30, 0, 0, time.UTC).Unix()),
			ArrivalDelay:      2,
			DepartureDelay:    3,
			StopSequence:      2,
		},
	}
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:                "5",
			IntermediateStops: stops,
		},
	}
	model := dao.ToModel()
	if len(model.IntermediateStops) != 2 {
		t.Errorf("expected 2 intermediate stops, got %d", len(model.IntermediateStops))
	}
	if model.IntermediateStops[1].Location.Lat != 13.0 {
		t.Errorf("expected stop Lat 13.0, got %f", model.IntermediateStops[1].Location.Lat)
	}
}

func TestTripDAO_ToModel_StressManyStops(t *testing.T) {
	const numStops = 1000
	stops := make([]jsonb.Stop, numStops)
	for i := 0; i < numStops; i++ {
		stops[i] = jsonb.Stop{
			Location:          jsonb.Location{Lat: float64(i), Lon: float64(i), DisplayName: fmt.Sprintf("Stop %d", i)},
			ArrivalDateTime:   uint64(time.Now().Unix()),
			DepartureDateTime: uint64(time.Now().Unix()),
			ArrivalDelay:      int(i),
			DepartureDelay:    int(i),
			StopSequence:      int(i),
		}
	}
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:                "stress",
			IntermediateStops: stops,
		},
	}
	model := dao.ToModel()
	if len(model.IntermediateStops) != numStops {
		t.Errorf("expected %d intermediate stops, got %d", numStops, len(model.IntermediateStops))
	}
	for i := 0; i < numStops; i++ {
		if model.IntermediateStops[i].Location.Lat != float64(i) {
			t.Errorf("stop %d: expected Lat %f, got %f", i, float64(i), model.IntermediateStops[i].Location.Lat)
		}
	}
}

func TestTripDAO_ToModel_NegativePrice(t *testing.T) {
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:    "7",
			Price: pgtype.Numeric{Int: big.NewInt(-500), Exp: -2, Valid: true},
		},
	}
	model := dao.ToModel()
	if model.Price != -5.0 {
		t.Errorf("expected Price -5.0, got %f", model.Price)
	}
}

func TestTripDAO_ToModel_ZeroAvailableSeats(t *testing.T) {
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:             "8",
			AvailableSeats: 0,
		},
	}
	model := dao.ToModel()
	if model.AvailableSeats != 0 {
		t.Errorf("expected AvailableSeats 0, got %d", model.AvailableSeats)
	}
}

func TestTripDAO_ToModel_StatusActive(t *testing.T) {
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:     "9",
			Status: "ACTIVE",
		},
	}
	model := dao.ToModel()
	if model.Status != "ACTIVE" {
		t.Errorf("expected Status ACTIVE, got %s", model.Status)
	}
}

func TestTripDAO_ToModel_SmokeAndPetAllowed(t *testing.T) {
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID: "10",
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

func TestTripDAO_ToModel_DriverUsername(t *testing.T) {
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:             "11",
			DriverUsername: "testdriver",
		},
	}
	model := dao.ToModel()
	if model.Driver != "testdriver" {
		t.Errorf("expected DriverUsername testdriver, got %s", model.Driver)
	}
}

func TestTripDAO_ToModel_TenantField(t *testing.T) {
	dao := &repository.TripDAO{
		Trip: repository.Trip{
			ID:     "12",
			Tenant: "tenantX",
		},
	}
	model := dao.ToModel()
	if model.Tenant != "tenantX" {
		t.Errorf("expected Tenant tenantX, got %s", model.Tenant)
	}
}
