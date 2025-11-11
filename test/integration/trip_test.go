package integration

import (
	"car-pooling-go/internal/pb"
	"encoding/json"
	"testing"
	"time"

	gtfsrt "github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestTripControllerIntegration(t *testing.T) {

	var vehicle *pb.Vehicle
	var trip *pb.Trip

	// preconfigure
	t.Run("create vehicle (right)", func(t *testing.T) {

		vehicleResp, err := Routines.VehicleController.AddUserVehicle(ctxDriver, &pb.AddVehicleRequest{

			Make:         "Toyota",
			Model:        "Camry",
			Year:         2020,
			Color:        "Blue",
			LicensePlate: "XYZ003",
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
			LicensePlate: "XYZ003",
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
	t.Run("create trip (wrong: too many available seats against the vehicle capacity)", func(t *testing.T) {
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		_, err := Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 100, departureDate, arrivalDate)
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = available seats exceed vehicle capacity" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = available seats exceed vehicle capacity' error, got %v", err.Error())
		}
	})

	t.Run("create trip (wrong: user not authenticated)", func(t *testing.T) {
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		_, err := Routines.CreateTrip(ctxNotAuthenticated,
			*vehicle, pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 2, departureDate, arrivalDate)
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected 'rpc error: code = Unauthenticated desc = user not authenticated' error, got %v", err.Error())
		}
	})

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

	t.Run("get trip (wrong: trip id not found)", func(t *testing.T) {
		_, err := Routines.TripController.GetTrip(ctxDriver, &pb.GetTripRequest{Id: "fake-id"})
		if err == nil {
			t.Errorf("expected error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = trip not found" {
			t.Errorf("expected 'rpc error: code = NotFound desc = trip not found' error, got %v", err.Error())
		}
	})

	t.Run("get trip (right)", func(t *testing.T) {
		got, err := Routines.TripController.GetTrip(ctxDriver, &pb.GetTripRequest{Id: trip.Id})
		if err != nil {
			t.Errorf("failed to get trip: %v", err)
		}
		if got == nil {
			t.Errorf("expected trip to be non-nil")
		}
	})

	t.Run("get user trips (wrong: user not authenticated)", func(t *testing.T) {
		got, err := Routines.TripController.GetUserTrips(ctxNotAuthenticated, &pb.GetUserTripsRequest{})
		if err == nil {
			t.Errorf("expected error but got none")
		}
		if got != nil {
			t.Errorf("expected trip to be nil")
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected 'rpc error: code = Unauthenticated desc = user not authenticated' error, got %v", err.Error())
		}
	})

	t.Run("get user trips (right: no trip)", func(t *testing.T) {
		got, err := Routines.TripController.GetUserTrips(ctxPassenger, &pb.GetUserTripsRequest{})
		if err != nil {
			t.Fatalf("expected no error but got: %v", err)
		}
		if len(got.Trips) != 0 {
			t.Errorf("expected no trips but got: %v", got.Trips)
		}
	})

	t.Run("get user trips (right)", func(t *testing.T) {
		got, err := Routines.TripController.GetUserTrips(ctxDriver, &pb.GetUserTripsRequest{})
		if err != nil {
			t.Errorf("failed to get trip: %v", err)
		}
		if got == nil {
			t.Errorf("expected trip to be non-nil")
		}
		if len(got.Trips) <= 0 {
			t.Errorf("expected > 0 trip but got %d", len(got.Trips))
		}
	})

	// TODO: miss postgis integration with embedded testing postgres
	// t.Run("search trip (right)", func(t *testing.T) {
	// 	_, err := Routines.SearchTrip(ctx, pb.Location{Lat: 12.34, Lon: 56.78}, pb.Location{Lat: 12.34, Lon: 56.78}, "2025-05-05T12:00:00Z", 2)
	// 	if err != nil {
	// 		t.Fatalf("failed to search trip: %v", err)
	// 	}
	// })

	t.Run("update trip (wrong: id not found)", func(t *testing.T) {
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		editedTrip, err := Routines.UpdateTrip(ctxDriver, "fake-id", "ONGOING",
			*vehicle, pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 2, departureDate, arrivalDate)
		if editedTrip != nil {
			t.Fatalf("expected edited trip to be nil, got %+v", editedTrip)
		}
		if err == nil {
			t.Fatalf("failed to update trip: %v", err)
		}
		if err.Error() != "rpc error: code = NotFound desc = trip not found" {
			t.Errorf("expected 'rpc error: code = NotFound desc = trip not found' error, got %v", err.Error())
		}
	})

	t.Run("update trip (wrong: too many available seats against the vehicle capacity)", func(t *testing.T) {
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		_, err := Routines.UpdateTrip(ctxDriver, trip.Id, "ONGOING", *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 100, departureDate, arrivalDate)
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = available seats exceed vehicle capacity" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = available seats exceed vehicle capacity' error, got %v", err.Error())
		}
	})

	t.Run("update trip (missing departureDate, arrivalDate)", func(t *testing.T) {
		status := "ONGOING"
		editedTrip, err := Routines.TripController.UpdateTrip(ctxDriver, &pb.UpdateTripRequest{
			Id:     trip.Id,
			From:   &pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			To:     &pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"},
			Status: &status,
		})
		if err != nil {
			t.Fatalf("expected no error but got %v", err)
		}
		if editedTrip == nil {
			t.Errorf("expected edited trip to be non-nil")
		}
	})

	t.Run("update trip (wrong: user not authenticated)", func(t *testing.T) {
		status := "ONGOING"
		_, err := Routines.TripController.UpdateTrip(ctxNotAuthenticated, &pb.UpdateTripRequest{
			Id:            trip.Id,
			From:          &pb.Location{Lat: 11.34, Lon: 54.78, DisplayName: "Start Point"},
			To:            &pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"},
			Status:        &status,
			VehicleId:     &vehicle.Id,
			ArrivalDate:   timestamppb.New(time.Now()),
			DepartureDate: timestamppb.New(time.Now()),
			IntermediateStops: []*pb.Stop{
				{
					StopSequence: 1,
					Location: &pb.Location{
						Lat: 11.34, Lon: 54.78, DisplayName: "Start Point",
					},
				},
				{
					StopSequence: 2,
					Location: &pb.Location{
						Lat: 12.34, Lon: 56.78, DisplayName: "End Point",
					},
				},
			},
		})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected 'rpc error: code = Unauthenticated desc = user not authenticated' error, got %v", err.Error())
		}
	})

	t.Run("update trip (right: partial update)", func(t *testing.T) {
		status := "COMPLETED"
		editedTrip, err := Routines.TripController.UpdateTrip(ctxDriver, &pb.UpdateTripRequest{
			Id:     trip.Id,
			Status: &status,
			// Other fields nil - should preserve existing values
		})
		if err != nil {
			t.Fatalf("failed to update trip: %v", err)
		}

		trip = editedTrip.Trip
	})

	t.Run("update trip (right)", func(t *testing.T) {
		status := "ONGOING"
		editedTrip, err := Routines.TripController.UpdateTrip(ctxDriver, &pb.UpdateTripRequest{
			Id:            trip.Id,
			From:          &pb.Location{Lat: 11.34, Lon: 54.78, DisplayName: "Start Point"},
			To:            &pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"},
			Status:        &status,
			VehicleId:     &vehicle.Id,
			ArrivalDate:   timestamppb.New(time.Now()),
			DepartureDate: timestamppb.New(time.Now()),
			IntermediateStops: []*pb.Stop{
				{
					StopSequence: 1,
					Location: &pb.Location{
						Lat: 11.34, Lon: 54.78, DisplayName: "Start Point",
					},
				},
				{
					StopSequence: 2,
					Location: &pb.Location{
						Lat: 12.34, Lon: 56.78, DisplayName: "End Point",
					},
				},
			},
		})
		if err != nil {
			t.Fatalf("failed to update trip: %v", err)
		}

		trip = editedTrip.Trip
	})

	t.Run("get otp gtfs trip list (right)", func(t *testing.T) {

		// get feed from current postgres testing instance
		feed, err := Routines.GtfsService.GtfsTripUpdate(ctxNotAuthenticated, "spoke8")
		if err != nil {
			t.Fatalf("failed to get GTFS trip update: %v", err)
		}

		// recreate the gtfs feed message
		var expectedMessage gtfsrt.FeedMessage
		expectedMessage = gtfsrt.FeedMessage{}
		err = proto.Unmarshal(feed, &expectedMessage)
		if err != nil {
			t.Fatalf("failed to unmarshal GTFS trip update: %v", err)
		}

		// check header
		head := expectedMessage.Header
		if head == nil {
			t.Fatalf("expected GTFS trip update header to be present")
		}
		if head.GtfsRealtimeVersion == nil || *head.GtfsRealtimeVersion == "" {
			t.Fatalf("expected GTFS trip update header GTFSRealtimeVersion to be present")
		}
		if head.Incrementality == nil {
			t.Fatalf("expected GTFS trip update header Incrementality to be present")
		}
		if head.Timestamp == nil || *head.Timestamp == 0 {
			t.Fatalf("expected GTFS trip update header Timestamp to be present and non-zero")
		}
		if len(expectedMessage.Entity) == 0 {
			t.Fatalf("expected GTFS trip update entity to be present and not-empty")
		}

		entity := expectedMessage.Entity[0]
		entityTrip := entity.TripUpdate.Trip

		// check on trip
		if entityTrip.TripId == nil || *entityTrip.TripId == "" {
			t.Fatalf("expected GTFS trip update entity trip ID to be present")
		}
		if entityTrip.StartDate == nil || *entityTrip.StartDate == "" {
			t.Fatalf("expected GTFS trip update entity start date to be present")
		}
		if entityTrip.StartTime == nil || *entityTrip.StartTime == "" {
			t.Fatalf("expected GTFS trip update entity start time to be present")
		}
		if entityTrip.ScheduleRelationship == nil {
			t.Fatalf("expected GTFS trip update entity schedule relationship to be present")
		}

		// check on trip vehicle
		entityVehicle := entity.TripUpdate.Vehicle
		if entityVehicle == nil {
			t.Fatalf("expected GTFS trip update entity vehicle to be present")
		}
		if entityVehicle.Id == nil || *entityVehicle.Id == "" {
			t.Fatalf("expected GTFS trip update entity vehicle ID to be present")
		}
		if entityVehicle.Label == nil || *entityVehicle.Label == "" {
			t.Fatalf("expected GTFS trip update entity vehicle label to be present")
		}
		if entityVehicle.LicensePlate == nil || *entityVehicle.LicensePlate == "" {
			t.Fatalf("expected GTFS trip update entity vehicle license plate to be present")
		}

		// check on trip stop time update
		entityStopTimes := entity.TripUpdate.StopTimeUpdate
		if entityStopTimes == nil {
			t.Fatalf("expected GTFS trip update entity stop time update to be present")
		}
		if len(entityStopTimes) == 0 {
			t.Fatalf("expected GTFS trip update entity stop time update to have elements")
		}

		// check stopSequence in each entityStopTime does not repeat
		stopSequenceMap := make(map[uint32]struct{})
		var minSeq, maxSeq uint32
		for i, stopTime := range entityStopTimes {
			if stopTime.StopSequence == nil {
				t.Fatalf("expected GTFS trip update entity stop time update stop sequence to be present")
			}
			stopSequence := *(stopTime.StopSequence)
			if _, exists := stopSequenceMap[stopSequence]; exists {
				t.Fatalf("expected GTFS trip update entity stop time update stop sequence to be unique, found duplicate: %d", stopSequence)
			}
			stopSequenceMap[stopSequence] = struct{}{}
			if i == 0 || stopSequence < minSeq {
				minSeq = stopSequence
			}
			if i == 0 || stopSequence > maxSeq {
				maxSeq = stopSequence
			}
		}
		// Check for missing sequence numbers and order
		for seq := minSeq; seq <= maxSeq; seq++ {
			if _, exists := stopSequenceMap[seq]; !exists {
				t.Fatalf("expected GTFS trip update entity stop time update stop sequence to be continuous, missing: %d", seq)
			}
		}
		if int(maxSeq-minSeq+1) != len(entityStopTimes) {
			t.Fatalf("expected GTFS trip update entity stop time update stop sequence to be ordered and continuous from %d to %d", minSeq, maxSeq)
		}
	})

	t.Run("delete vehicle (right: trip foreign key constraint)", func(t *testing.T) {
		_, err := Routines.VehicleController.DeleteUserVehicle(ctxDriver, &pb.DeleteVehicleRequest{
			Id: vehicle.Id,
		})
		if err != nil {
			t.Fatalf("expected no error but got: %v", err.Error())
		}
	})

	// test foreign key constraint error
	t.Run("delete trip (wrong: user not owner)", func(t *testing.T) {
		deletedTripRes, err := Routines.TripController.DeleteTrip(ctxAttacker, &pb.DeleteTripRequest{
			Id: trip.Id,
		})
		if deletedTripRes != nil {
			t.Errorf("expected deleted trip to be nil, got %+v", deletedTripRes)
		}
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = PermissionDenied desc = user does not have permission to update this trip (tenant: spoke8, trip tenant: spoke8)" {
			t.Errorf("expected 'rpc error: code = PermissionDenied desc = user does not have permission to update this trip (tenant: spoke8, trip tenant: spoke8)' error, got %v", err)
		}
	})

	t.Run("delete trip (wrong: id not exists)", func(t *testing.T) {
		deletedTripRes, err := Routines.TripController.DeleteTrip(ctxDriver, &pb.DeleteTripRequest{
			Id: "fake-id",
		})
		if deletedTripRes != nil {
			t.Errorf("expected deleted trip to be nil, got %+v", deletedTripRes)
		}
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = trip not found" {
			t.Errorf("expected 'rpc error: code = NotFound desc = trip not found' error, got %v", err)
		}
	})

	t.Run("delete trip (wrong: user not authenticated)", func(t *testing.T) {
		_, err := Routines.TripController.DeleteTrip(ctxNotAuthenticated, &pb.DeleteTripRequest{
			Id: trip.Id,
		})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected 'rpc error: code = Unauthenticated desc = user not authenticated' error, got %v", err.Error())
		}
	})

	t.Run("delete trip (right)", func(t *testing.T) {
		deletedTripRes, err := Routines.TripController.DeleteTrip(ctxDriver, &pb.DeleteTripRequest{
			Id: trip.Id,
		})
		if err != nil {
			t.Fatalf("failed to delete trip: %v", err)
		}
		if deletedTripRes.TripId != trip.Id {
			t.Errorf("expected deleted trip ID to be %s, got %s",
				trip.Id, deletedTripRes.TripId)
		}
	})

	// concurrent

	t.Run("unauthorized delete attempt (different passenger)", func(t *testing.T) {
		// Create a fresh trip with 2 seats
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		resultTrip, err := Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 2, departureDate, arrivalDate)
		if err != nil {
			t.Fatalf("failed to create trip: %v", err)
		}

		// Passenger A books 1 seat
		if err := Routines.CreateBook(ctxPassenger, *resultTrip, 1, "passenger", "PENDING"); err != nil {
			t.Fatalf("Passenger A failed to create book: %v", err)
		}

		// Passenger B tries to delete Passenger A's booking (should fail)
		err = Routines.DeleteBook(ctxPassenger2, *resultTrip, "PENDING")
		if err == nil {
			t.Fatalf("expected unauthorized delete error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = passenger book request not found" {
			t.Errorf("expected unauthorized delete error, got: %v", err)
		}
	})

}
