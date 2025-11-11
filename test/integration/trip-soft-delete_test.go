package integration

import (
	"car-pooling-go/internal/pb"
	"encoding/json"
	"testing"
	"time"
)

func TestTripSoftDeleteIntegration(t *testing.T) {

	var vehicle *pb.Vehicle
	var trip *pb.Trip

	// preconfigure
	t.Run("create vehicle (right)", func(t *testing.T) {

		vehicleResp, err := Routines.VehicleController.AddUserVehicle(ctxDriver, &pb.AddVehicleRequest{
			Make:         "Toyota",
			Model:        "Camry",
			Year:         2020,
			Color:        "Blue",
			LicensePlate: "XYZ001",
			Type:         "CAR",
			Seats:        5,
			FuelType:     "PETROL",
			Ac:           true,
			Photo:        "",
		})

		if err != nil {
			t.Fatalf("failed to create vehicle: %v", err)
		}

		// Assertions
		expected := pb.Vehicle{
			Make:         "Toyota",
			Model:        "Camry",
			Year:         2020,
			Color:        "Blue",
			LicensePlate: "XYZ001",
			Type:         "CAR",
			Seats:        5,
			FuelType:     "PETROL",
			Ac:           true,
			Photo:        "",
		}

		if vehicleResp.Vehicle.Id == "" {
			t.Error("vehicle ID is empty")
		}

		expected.Id = vehicleResp.Vehicle.Id
		expected.CreatedAt = vehicleResp.Vehicle.CreatedAt
		expected.UpdatedAt = vehicleResp.Vehicle.UpdatedAt

		// Compare by marshaling to JSON to avoid copying sync.Mutex
		expectedJSON, err1 := json.Marshal(expected)
		gotJSON, err2 := json.Marshal(vehicleResp.Vehicle)
		if err1 != nil || err2 != nil {
			t.Fatalf("failed to marshal vehicles: %v %v", err1, err2)
		}
		if string(expectedJSON) != string(gotJSON) {
			t.Errorf("vehicle mismatch (-expected +got):\nexpected: %s\ngot: %s", expectedJSON, gotJSON)
		}

		vehicle = vehicleResp.Vehicle
	})

	// start test story
	t.Run("create trip (right)", func(t *testing.T) {
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		resultTrip, err := Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 2, departureDate, arrivalDate)
		if err != nil {
			t.Errorf("failed to create trip: %v", err)
		}

		trip = resultTrip
	})

	t.Run("create book (right)", func(t *testing.T) {

		if err := Routines.CreateBook(ctxPassenger, *trip, 2, "passenger", "PENDING"); err != nil {
			t.Fatalf("failed to create book: %v", err)
		}
	})

	t.Run("soft delete trip (involved books exist)", func(t *testing.T) {
		softDeletedTripRes, err := Routines.TripController.DeleteTrip(ctxDriver, &pb.DeleteTripRequest{
			Id: trip.Id,
		})
		if err != nil {
			t.Fatalf("failed to soft delete trip: %v", err)
		}
		if softDeletedTripRes.TripId == "" {
			t.Errorf("expected soft deleted trip ID to be %s, got %s",
				trip.Id, softDeletedTripRes.TripId)
		}
		if softDeletedTripRes.Message != "trip marked as deleted" {
			t.Errorf("expected soft delete message to be %q, got %q",
				"trip marked as deleted", softDeletedTripRes.Message)
		}
	})

	t.Run("delete vehicle (right: should return entity error)", func(t *testing.T) {
		_, err := Routines.VehicleController.DeleteUserVehicle(ctxDriver, &pb.DeleteVehicleRequest{
			Id: vehicle.Id,
		})
		if err != nil {
			t.Fatalf("expected no error when deleting vehicle, got: %v", err.Error())
		}
	})
}
