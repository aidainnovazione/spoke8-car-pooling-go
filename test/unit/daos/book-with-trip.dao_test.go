package daos_test

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/repository"
	"car-pooling-go/internal/repository/jsonb"
	"math/big"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestBookWithTripDAO_ToModel_Basic(t *testing.T) {
	dao := &repository.BookWithTripDAO{
		Single: repository.GetUserBooksRow{
			Tenant:            "tenant1",
			Status:            "confirmed",
			PassengerUsername: "user1",
			TripID:            "123",
			BookedSeats:       2,
			CreatedAt:         pgtype.Timestamptz{Time: time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC), Valid: true},
			UpdatedAt:         pgtype.Timestamptz{Time: time.Date(2024, 6, 2, 10, 0, 0, 0, time.UTC), Valid: true},
			Trip: repository.Trip{
				Price:          pgtype.Numeric{Int: big.NewInt(1550), Exp: -2, Valid: true},
				FromLat:        45.0,
				FromLon:        9.0,
				ToLat:          46.0,
				ToLon:          10.0,
				Status:         "active",
				DriverUsername: "driver1",
				DepartureDate:  pgtype.Timestamptz{Time: time.Date(2024, 6, 3, 8, 0, 0, 0, time.UTC), Valid: true},
				ArrivalDate:    pgtype.Timestamptz{Time: time.Date(2024, 6, 3, 12, 0, 0, 0, time.UTC), Valid: true},
				AvailableSeats: 3,
				Rules: jsonb.Rules{
					"IsSmokeAllowed",
				},
				IntermediateStops: []jsonb.Stop{
					{
						Location:          jsonb.Location{Lat: 45.5, Lon: 9.5},
						ArrivalDateTime:   1717400000,
						ArrivalDelay:      5,
						DepartureDateTime: 1717400600,
						DepartureDelay:    3,
						StopSequence:      1,
					},
				},
			},
		},
	}

	model := dao.ToModel()

	if model.Tenant != "tenant1" {
		t.Errorf("expected Tenant tenant1, got %s", model.Tenant)
	}
	if model.Status != models.BookStatus("confirmed") {
		t.Errorf("expected Status confirmed, got %s", model.Status)
	}
	if model.Passenger != "user1" {
		t.Errorf("expected Passenger user1, got %s", model.Passenger)
	}
	if model.Trip.Id != "123" {
		t.Errorf("expected Trip.Id 123, got %s", model.Trip.Id)
	}
	if model.Trip.Price != 15.5 {
		t.Errorf("expected Trip.Price 15.5, got %f", model.Trip.Price)
	}
	if len(model.Trip.IntermediateStops) != 1 {
		t.Errorf("expected 1 intermediate stop, got %d", len(model.Trip.IntermediateStops))
	}
	if model.BookedSeats != 2 {
		t.Errorf("expected BookedSeats 2, got %d", model.BookedSeats)
	}
	if !model.CreatedAt.Equal(time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("unexpected CreatedAt value")
	}
	if !model.UpdatedAt.Equal(time.Date(2024, 6, 2, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("unexpected UpdatedAt value")
	}
}

func TestBookWithTripDAO_ToModel_EmptyStops(t *testing.T) {
	dao := &repository.BookWithTripDAO{
		Single: repository.GetUserBooksRow{
			Tenant:            "tenant2",
			Status:            "pending",
			PassengerUsername: "user2",
			TripID:            "456",
			BookedSeats:       1,
			CreatedAt:         pgtype.Timestamptz{Time: time.Now(), Valid: true},
			UpdatedAt:         pgtype.Timestamptz{Time: time.Now(), Valid: true},
			Trip: repository.Trip{
				Price:          pgtype.Numeric{Int: big.NewInt(2000), Exp: -2, Valid: true},
				FromLat:        47.0,
				FromLon:        11.0,
				ToLat:          48.0,
				ToLon:          12.0,
				Status:         "inactive",
				DriverUsername: "driver2",
				DepartureDate:  pgtype.Timestamptz{Time: time.Now(), Valid: true},
				ArrivalDate:    pgtype.Timestamptz{Time: time.Now(), Valid: true},
				AvailableSeats: 4,
				Rules: jsonb.Rules{
					"IsPetAllowed",
				},
				IntermediateStops: []jsonb.Stop{},
			},
		},
	}

	model := dao.ToModel()

	if len(model.Trip.IntermediateStops) != 0 {
		t.Errorf("expected 0 intermediate stops, got %d", len(model.Trip.IntermediateStops))
	}
}
func TestBookWithTripDAO_ToModel_InvalidNumeric(t *testing.T) {
	dao := &repository.BookWithTripDAO{
		Single: repository.GetUserBooksRow{
			Tenant:            "tenant3",
			Status:            "cancelled",
			PassengerUsername: "user3",
			TripID:            "789",
			BookedSeats:       0,
			CreatedAt:         pgtype.Timestamptz{Time: time.Now(), Valid: true},
			UpdatedAt:         pgtype.Timestamptz{Time: time.Now(), Valid: true},
			Trip: repository.Trip{
				Price:             pgtype.Numeric{Valid: false},
				FromLat:           49.0,
				FromLon:           13.0,
				ToLat:             50.0,
				ToLon:             14.0,
				Status:            "cancelled",
				DriverUsername:    "driver3",
				DepartureDate:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
				ArrivalDate:       pgtype.Timestamptz{Time: time.Now(), Valid: true},
				AvailableSeats:    0,
				Rules:             jsonb.Rules{},
				IntermediateStops: nil,
			},
		},
	}

	model := dao.ToModel()
	if model.Trip.Price != 0 {
		t.Errorf("expected Trip.Price 0 for invalid numeric, got %f", model.Trip.Price)
	}
}

func TestBookWithTripDAO_ToModel_MultipleStops(t *testing.T) {
	dao := &repository.BookWithTripDAO{
		Single: repository.GetUserBooksRow{
			Tenant:            "tenant4",
			Status:            "confirmed",
			PassengerUsername: "user4",
			TripID:            "101",
			BookedSeats:       3,
			CreatedAt:         pgtype.Timestamptz{Time: time.Now(), Valid: true},
			UpdatedAt:         pgtype.Timestamptz{Time: time.Now(), Valid: true},
			Trip: repository.Trip{
				Price:          pgtype.Numeric{Int: big.NewInt(5000), Exp: -2, Valid: true},
				FromLat:        51.0,
				FromLon:        15.0,
				ToLat:          52.0,
				ToLon:          16.0,
				Status:         "active",
				DriverUsername: "driver4",
				DepartureDate:  pgtype.Timestamptz{Time: time.Now(), Valid: true},
				ArrivalDate:    pgtype.Timestamptz{Time: time.Now(), Valid: true},
				AvailableSeats: 5,
				Rules: jsonb.Rules{
					"IsSmokeAllowed",
					"IsPetAllowed",
				},
				IntermediateStops: []jsonb.Stop{
					{
						Location:          jsonb.Location{Lat: 51.5, Lon: 15.5},
						ArrivalDateTime:   1717401000,
						ArrivalDelay:      2,
						DepartureDateTime: 1717401600,
						DepartureDelay:    1,
						StopSequence:      1,
					},
					{
						Location:          jsonb.Location{Lat: 51.7, Lon: 15.7},
						ArrivalDateTime:   1717402000,
						ArrivalDelay:      4,
						DepartureDateTime: 1717402600,
						DepartureDelay:    2,
						StopSequence:      2,
					},
				},
			},
		},
	}

	model := dao.ToModel()
	if len(model.Trip.IntermediateStops) != 2 {
		t.Errorf("expected 2 intermediate stops, got %d", len(model.Trip.IntermediateStops))
	}
}

func TestBookWithTripDAO_ToModel_Stress(t *testing.T) {
	for i := 0; i < 1000; i++ {
		dao := &repository.BookWithTripDAO{
			Single: repository.GetUserBooksRow{
				Tenant:            "tenant_stress",
				Status:            "confirmed",
				PassengerUsername: "user_stress",
				TripID:            "stress_id",
				BookedSeats:       int32(i % 5),
				CreatedAt:         pgtype.Timestamptz{Time: time.Now(), Valid: true},
				UpdatedAt:         pgtype.Timestamptz{Time: time.Now(), Valid: true},
				Trip: repository.Trip{
					Price:          pgtype.Numeric{Int: big.NewInt(int64(i * 100)), Exp: -2, Valid: true},
					FromLat:        float64(i),
					FromLon:        float64(i + 1),
					ToLat:          float64(i + 2),
					ToLon:          float64(i + 3),
					Status:         "active",
					DriverUsername: "driver_stress",
					DepartureDate:  pgtype.Timestamptz{Time: time.Now(), Valid: true},
					ArrivalDate:    pgtype.Timestamptz{Time: time.Now(), Valid: true},
					AvailableSeats: int32(i % 7),
					Rules: func() jsonb.Rules {
						rules := jsonb.Rules{}
						if i%2 == 0 {
							rules = append(rules, "IsSmokeAllowed")
						}
						if i%3 == 0 {
							rules = append(rules, "IsPetAllowed")
						}
						return rules
					}(),
					IntermediateStops: []jsonb.Stop{
						{
							Location:          jsonb.Location{Lat: float64(i) + 0.5, Lon: float64(i) + 1.5},
							ArrivalDateTime:   uint64(1717400000 + i),
							ArrivalDelay:      i % 10,
							DepartureDateTime: uint64(1717400600 + i),
							DepartureDelay:    i % 5,
							StopSequence:      i % 3,
						},
					},
				},
			},
		}
		model := dao.ToModel()
		if float64(model.Trip.Price) != float64(i*100)/100.0 {
			t.Errorf("iteration %d: expected Trip.Price %f, got %f", i, float64(i*100)/100.0, model.Trip.Price)
		}
		if len(model.Trip.IntermediateStops) != 1 {
			t.Errorf("iteration %d: expected 1 intermediate stop, got %d", i, len(model.Trip.IntermediateStops))
		}
	}
}
