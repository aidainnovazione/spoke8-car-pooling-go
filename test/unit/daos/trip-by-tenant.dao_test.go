package daos_test

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/repository"
	"car-pooling-go/internal/repository/jsonb"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestTenantTripsWithVehicleDAO_ToModel(t *testing.T) {
	now := time.Now()
	dao := &repository.TripByTenantDAO{
		Single: repository.GetTenantTripsWithVehicleRow{
			Trip: repository.Trip{
				ID:             "2",
				FromLat:        47.0,
				FromLon:        11.0,
				ToLat:          48.0,
				ToLon:          12.0,
				DepartureDate:  pgtype.Timestamptz{Time: now},
				ArrivalDate:    pgtype.Timestamptz{Time: now},
				Status:         string(models.COMPLETED),
				AvailableSeats: 2,
				Price:          pgtype.Numeric{Int: big.NewInt(1575), Exp: -2, Valid: true}, // 15.75
				IntermediateStops: []jsonb.Stop{
					{
						ArrivalDateTime:   uint64(now.Add(20 * time.Minute).Unix()),
						ArrivalDelay:      3,
						DepartureDateTime: uint64(now.Add(25 * time.Minute).Unix()),
						DepartureDelay:    1,
						StopSequence:      1,
					},
				},
				Rules: jsonb.Rules{
					"IsSmokeAllowed", "IsPetAllowed", "IsLuggageAllowed", "IsFFP2MaskRequired",
				},
				DriverUsername: "driver2",
				Tenant:         "tenant2",
				VehicleID:      "202",
				CreatedAt:      pgtype.Timestamptz{Time: now},
				UpdatedAt:      pgtype.Timestamptz{Time: now},
			},
			Vehicle: repository.Vehicle{},
		},
	}

	trip := dao.ToModel()

	if trip.Id != dao.Single.Trip.ID {
		t.Errorf("expected Id %s, got %s", dao.Single.Trip.ID, trip.Id)
	}
	if trip.Price != 15.75 {
		t.Errorf("expected Price 15.75, got %f", trip.Price)
	}
	if len(trip.IntermediateStops) != 1 {
		t.Errorf("expected 1 IntermediateStop, got %d", len(trip.IntermediateStops))
	}
	rules := trip.Rules
	if !slices.Contains(rules, "IsFFP2MaskRequired") {
		t.Errorf("expected Rule IsFFP2MaskRequired %v, got %v", dao.Single.Trip.Rules, rules)
	}
	if !slices.Contains(rules, "IsLuggageAllowed") {
		t.Errorf("expected Rule IsLuggageAllowed %v, got %v", dao.Single.Trip.Rules, rules)
	}
	if !slices.Contains(rules, "IsPetAllowed") {
		t.Errorf("expected Rule IsPetAllowed %v, got %v", dao.Single.Trip.Rules, rules)
	}
	if !slices.Contains(rules, "IsSmokeAllowed") {
		t.Errorf("expected Rule IsSmokeAllowed %v, got %v", dao.Single.Trip.Rules, rules)
	}
	if trip.Driver != dao.Single.Trip.DriverUsername {
		t.Errorf("expected Driver %s, got %s", dao.Single.Trip.DriverUsername, trip.Driver)
	}
	if trip.Tenant != dao.Single.Trip.Tenant {
		t.Errorf("expected Tenant %s, got %s", dao.Single.Trip.Tenant, trip.Tenant)
	}
}
func TestTenantTripsWithVehicleDAO_ToModel_EmptyStops(t *testing.T) {
	now := time.Now()
	dao := &repository.TripByTenantDAO{
		Single: repository.GetTenantTripsWithVehicleRow{
			Trip: repository.Trip{
				ID:                "3",
				FromLat:           49.0,
				FromLon:           13.0,
				ToLat:             50.0,
				ToLon:             14.0,
				DepartureDate:     pgtype.Timestamptz{Time: now},
				ArrivalDate:       pgtype.Timestamptz{Time: now},
				Status:            "ACTIVE",
				AvailableSeats:    4,
				Price:             pgtype.Numeric{Int: big.NewInt(2000), Exp: -2, Valid: true},
				IntermediateStops: []jsonb.Stop{},
				Rules: jsonb.Rules{
					"IsPetAllowed",
				},
				DriverUsername: "driver3",
				Tenant:         "tenant3",
				VehicleID:      "203",
				CreatedAt:      pgtype.Timestamptz{Time: now},
				UpdatedAt:      pgtype.Timestamptz{Time: now},
			},
			Vehicle: repository.Vehicle{},
		},
	}

	trip := dao.ToModel()

	if trip.Id != dao.Single.Trip.ID {
		t.Errorf("expected Id %s, got %s", dao.Single.Trip.ID, trip.Id)
	}
	if trip.Price != 20.00 {
		t.Errorf("expected Price 20.00, got %f", trip.Price)
	}
	if len(trip.IntermediateStops) != 0 {
		t.Errorf("expected 0 IntermediateStops, got %d", len(trip.IntermediateStops))
	}
	if !slices.Contains(trip.Rules, "IsPetAllowed") {
		t.Errorf("expected 'IsPetAllowed' in Rules array, got %v", trip.Rules)
	}
	if trip.Driver != dao.Single.Trip.DriverUsername {
		t.Errorf("expected Driver %s, got %s", dao.Single.Trip.DriverUsername, trip.Driver)
	}
	if trip.Tenant != dao.Single.Trip.Tenant {
		t.Errorf("expected Tenant %s, got %s", dao.Single.Trip.Tenant, trip.Tenant)
	}
}

func TestTenantTripsWithVehicleDAO_ToModel_InvalidPrice(t *testing.T) {
	now := time.Now()
	dao := &repository.TripByTenantDAO{
		Single: repository.GetTenantTripsWithVehicleRow{
			Trip: repository.Trip{
				ID:                "4",
				FromLat:           51.0,
				FromLon:           15.0,
				ToLat:             52.0,
				ToLon:             16.0,
				DepartureDate:     pgtype.Timestamptz{Time: now},
				ArrivalDate:       pgtype.Timestamptz{Time: now},
				Status:            string(models.CANCELLED),
				AvailableSeats:    0,
				Price:             pgtype.Numeric{Valid: false},
				IntermediateStops: nil,
				Rules: jsonb.Rules{
					"IsPetAllowed",
					"IsSmokeAllowed",
					"IsLuggageAllowed",
					"IsFFP2MaskRequired",
				},
				DriverUsername: "driver4",
				Tenant:         "tenant4",
				VehicleID:      "204",
				CreatedAt:      pgtype.Timestamptz{Time: now},
				UpdatedAt:      pgtype.Timestamptz{Time: now},
			},
			Vehicle: repository.Vehicle{},
		},
	}

	trip := dao.ToModel()

	if trip.Price != 0 {
		t.Errorf("expected Price 0, got %f", trip.Price)
	}
	if trip.Status != models.CANCELLED {
		t.Errorf("expected Status %s, got %s", models.CANCELLED, trip.Status)
	}
	rules := trip.Rules
	if !slices.Contains(rules, "IsPetAllowed") {
		t.Errorf("expected IsPetAllowed in Rules array, got %v", rules)
	}
	if !slices.Contains(rules, "IsSmokeAllowed") {
		t.Errorf("expected IsSmokeAllowed in Rules array, got %v", rules)
	}
	if !slices.Contains(rules, "IsLuggageAllowed") {
		t.Errorf("expected IsLuggageAllowed in Rules array, got %v", rules)
	}
	if !slices.Contains(rules, "IsFFP2MaskRequired") {
		t.Errorf("expected IsFFP2MaskRequired in Rules array, got %v", rules)
	}
}
func TestTenantTripsWithVehicleDAO_ToModel_NegativePrice(t *testing.T) {
	now := time.Now()
	dao := &repository.TripByTenantDAO{
		Single: repository.GetTenantTripsWithVehicleRow{
			Trip: repository.Trip{
				ID:                "5",
				FromLat:           53.0,
				FromLon:           17.0,
				ToLat:             54.0,
				ToLon:             18.0,
				DepartureDate:     pgtype.Timestamptz{Time: now},
				ArrivalDate:       pgtype.Timestamptz{Time: now},
				Status:            "ACTIVE",
				AvailableSeats:    1,
				Price:             pgtype.Numeric{Int: big.NewInt(-500), Exp: -2, Valid: true}, // -5.00
				IntermediateStops: nil,
				Rules:             jsonb.Rules{},
				DriverUsername:    "driver5",
				Tenant:            "tenant5",
				VehicleID:         "205",
				CreatedAt:         pgtype.Timestamptz{Time: now},
				UpdatedAt:         pgtype.Timestamptz{Time: now},
			},
			Vehicle: repository.Vehicle{},
		},
	}

	trip := dao.ToModel()

	if trip.Price != -5.00 {
		t.Errorf("expected Price -5.00, got %f", trip.Price)
	}
}

func TestTenantTripsWithVehicleDAO_ToModel_MultipleStops(t *testing.T) {
	now := time.Now()
	dao := &repository.TripByTenantDAO{
		Single: repository.GetTenantTripsWithVehicleRow{
			Trip: repository.Trip{
				ID:             "6",
				FromLat:        55.0,
				FromLon:        19.0,
				ToLat:          56.0,
				ToLon:          20.0,
				DepartureDate:  pgtype.Timestamptz{Time: now},
				ArrivalDate:    pgtype.Timestamptz{Time: now},
				Status:         "ACTIVE",
				AvailableSeats: 3,
				Price:          pgtype.Numeric{Int: big.NewInt(3000), Exp: -2, Valid: true}, // 30.00
				IntermediateStops: []jsonb.Stop{
					{
						ArrivalDateTime:   uint64(now.Add(10 * time.Minute).Unix()),
						ArrivalDelay:      2,
						DepartureDateTime: uint64(now.Add(15 * time.Minute).Unix()),
						DepartureDelay:    0,
						StopSequence:      1,
					},
					{
						ArrivalDateTime:   uint64(now.Add(30 * time.Minute).Unix()),
						ArrivalDelay:      1,
						DepartureDateTime: uint64(now.Add(35 * time.Minute).Unix()),
						DepartureDelay:    2,
						StopSequence:      2,
					},
				},
				Rules: jsonb.Rules{
					"IsSmokeAllowed",
				},
				DriverUsername: "driver6",
				Tenant:         "tenant6",
				VehicleID:      "206",
				CreatedAt:      pgtype.Timestamptz{Time: now},
				UpdatedAt:      pgtype.Timestamptz{Time: now},
			},
			Vehicle: repository.Vehicle{},
		},
	}

	trip := dao.ToModel()

	if len(trip.IntermediateStops) != 2 {
		t.Errorf("expected 2 IntermediateStops, got %d", len(trip.IntermediateStops))
	}
	if trip.IntermediateStops[0].StopSequence != 1 || trip.IntermediateStops[1].StopSequence != 2 {
		t.Errorf("unexpected StopSequence values: %v", trip.IntermediateStops)
	}
}

func TestTenantTripsWithVehicleDAO_ToModel_ZeroAvailableSeats(t *testing.T) {
	now := time.Now()
	dao := &repository.TripByTenantDAO{
		Single: repository.GetTenantTripsWithVehicleRow{
			Trip: repository.Trip{
				ID:                "7",
				FromLat:           57.0,
				FromLon:           21.0,
				ToLat:             58.0,
				ToLon:             22.0,
				DepartureDate:     pgtype.Timestamptz{Time: now},
				ArrivalDate:       pgtype.Timestamptz{Time: now},
				Status:            "ACTIVE",
				AvailableSeats:    0,
				Price:             pgtype.Numeric{Int: big.NewInt(0), Exp: 0, Valid: true},
				IntermediateStops: nil,
				Rules:             jsonb.Rules{},
				DriverUsername:    "driver7",
				Tenant:            "tenant7",
				VehicleID:         "207",
				CreatedAt:         pgtype.Timestamptz{Time: now},
				UpdatedAt:         pgtype.Timestamptz{Time: now},
			},
			Vehicle: repository.Vehicle{},
		},
	}

	trip := dao.ToModel()

	if trip.AvailableSeats != 0 {
		t.Errorf("expected AvailableSeats 0, got %d", trip.AvailableSeats)
	}
}

func TestTenantTripsWithVehicleDAO_ToModel_Stress(t *testing.T) {
	now := time.Now()
	for i := 0; i < 1000; i++ {
		dao := &repository.TripByTenantDAO{
			Single: repository.GetTenantTripsWithVehicleRow{
				Trip: repository.Trip{
					ID:                string(rune(1000 + i)),
					FromLat:           float64(i),
					FromLon:           float64(i + 1),
					FromDisplayName:   "Start Point",
					ToLat:             float64(i + 2),
					ToLon:             float64(i + 3),
					ToDisplayName:     "End Point",
					DepartureDate:     pgtype.Timestamptz{Time: now},
					ArrivalDate:       pgtype.Timestamptz{Time: now},
					Status:            "ACTIVE",
					AvailableSeats:    int32(i % 5),
					Price:             pgtype.Numeric{Int: big.NewInt(int64(i * 100)), Exp: -2, Valid: true},
					IntermediateStops: nil,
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
					DriverUsername: "driver_stress",
					Tenant:         "tenant_stress",
					VehicleID:      "209",
					CreatedAt:      pgtype.Timestamptz{Time: now},
					UpdatedAt:      pgtype.Timestamptz{Time: now},
				},
				Vehicle: repository.Vehicle{},
			},
		}

		trip := dao.ToModel()
		if trip.Id != dao.Single.Trip.ID {
			t.Errorf("Stress test: expected Id %s, got %s", dao.Single.Trip.ID, trip.Id)
		}
		if trip.Price != float32(i) {
			t.Errorf("Stress test: expected Price %f, got %f", float32(i), trip.Price)
		}
	}
}
