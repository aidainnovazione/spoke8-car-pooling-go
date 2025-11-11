package integration

import (
	"car-pooling-go/internal/pb"
	"encoding/json"
	"testing"
	"time"
)

func TestBookControllerIntegration(t *testing.T) {

	var vehicle *pb.Vehicle
	var trip *pb.Trip

	// preconfigure
	t.Run("create vehicle (right)", func(t *testing.T) {

		vehicleResp, err := Routines.VehicleController.AddUserVehicle(ctxDriver, &pb.AddVehicleRequest{
			Make:         "Toyota",
			Model:        "Camry",
			Year:         2020,
			Color:        "Blue",
			LicensePlate: "XYZ121",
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
			LicensePlate: "XYZ121",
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

	t.Run("create trip (wrong: departureDate in the past)", func(t *testing.T) {
		departureDate := time.Now().Add(-72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		_, err := Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 2, departureDate, arrivalDate)
		if err == nil {
			t.Errorf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = DepartureDate must be in the future" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = DepartureDate must be in the future' : %v", err)
		}
	})

	t.Run("create trip (wrong: arrivalDate in the past)", func(t *testing.T) {
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(-78 * time.Hour)
		_, err := Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 2, departureDate, arrivalDate)
		if err == nil {
			t.Errorf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = ArrivalDate must be after DepartureDate" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = ArrivalDate must be after DepartureDate' : %v", err)
		}
	})

	t.Run("create trip (wrong: missing from.displayName)", func(t *testing.T) {
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		_, err := Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 2, departureDate, arrivalDate)
		if err == nil {
			t.Errorf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = missing From.DisplayName" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = missing From.DisplayName' : %v", err)
		}
	})

	t.Run("create trip (wrong: missing to.displayName)", func(t *testing.T) {
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		_, err := Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78}, 2, departureDate, arrivalDate)
		if err == nil {
			t.Errorf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = missing To.DisplayName" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = missing To.DisplayName' : %v", err)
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

	// start test story
	t.Run("process book (wrong: no pending request)", func(t *testing.T) {

		err := Routines.ProcessBook(ctxDriver, *trip, "CONFIRMED", "admin")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = passenger book request not found" {
			t.Fatalf("expected error: 'rpc error: code = NotFound desc = passenger book request not found' but got: %v", err)
		}
	})

	t.Run("create book (wrong: too many booked seats)", func(t *testing.T) {
		err := Routines.CreateBook(ctxPassenger, *trip, 10, "passenger", "PENDING")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = not enough available seats for booking" {
			t.Fatalf("expected error: 'rpc error: code = InvalidArgument desc = not enough available seats for booking' error but got: %v", err)
		}
	})

	t.Run("create book (wrong: booked sets negative)", func(t *testing.T) {
		err := Routines.CreateBook(ctxPassenger, *trip, -2, "passenger", "PENDING")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = booked seats must be greater than 0" {
			t.Fatalf("expected error: 'rpc error: code = InvalidArgument desc = booked seats must be greater than 0' but got: %v", err)
		}
	})

	t.Run("create book (wrong: booked 0 seats)", func(t *testing.T) {
		err := Routines.CreateBook(ctxPassenger, *trip, 0, "passenger", "PENDING")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = booked seats must be greater than 0" {
			t.Fatalf("expected error: 'rpc error: code = InvalidArgument desc = booked seats must be greater than 0' but got: %v", err)
		}
	})

	t.Run("create book (wrong: user not authenticated)", func(t *testing.T) {
		err := Routines.CreateBook(ctxNotAuthenticated, *trip, 2, "attacker", "PENDING")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected error 'rpc error: code = Unauthenticated desc = user not authenticated' but got: %v", err.Error())
		}
	})

	t.Run("create book (wrong: driver not allowed to book their own trips)", func(t *testing.T) {
		err := Routines.CreateBook(ctxDriver, *trip, 2, "admin", "PENDING")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = PermissionDenied desc = driver cannot book their own trip" {
			t.Errorf("expected error 'rpc error: code = PermissionDenied desc = driver cannot book their own trip' but got: %v", err.Error())
		}
	})

	t.Run("create book (wrong: different tenant)", func(t *testing.T) {
		err := Routines.CreateBook(ctxAnotherTenant, *trip, 2, "attacker", "PENDING")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = trip not found" {
			t.Errorf("expected error 'rpc error: code = NotFound desc = trip not found' but got: %v", err.Error())
		}
	})

	t.Run("create book (wrong: trip not found)", func(t *testing.T) {
		wrongTrip := pb.Trip{Id: "wrong-trip-id"}
		err := Routines.CreateBook(ctxPassenger, wrongTrip, 2, "passenger", "PENDING")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = trip not found" {
			t.Errorf("expected error 'rpc error: code = NotFound desc = trip not found' but got: %v", err.Error())
		}
	})

	t.Run("create book (right)", func(t *testing.T) {
		if err := Routines.CreateBook(ctxPassenger, *trip, 2, "passenger", "PENDING"); err != nil {
			t.Fatalf("failed to create book: %v", err)
		}
	})

	t.Run("get passenger books (wrong: user not authenticated)", func(t *testing.T) {
		_, err := Routines.BookController.GetPassengerBooks(ctxNotAuthenticated, &pb.GetPassengerBooksRequest{})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected error 'rpc error: code = Unauthenticated desc = user not authenticated' but got: %v", err.Error())
		}
	})

	t.Run("get passenger books (right: no books)", func(t *testing.T) {
		books, err := Routines.BookController.GetPassengerBooks(ctxPassenger2, &pb.GetPassengerBooksRequest{})
		if err != nil {
			t.Fatalf("expected no error but got: %v", err)
		}
		if len(books.Books) != 0 {
			t.Errorf("expected no books but got: %v", books)
		}
	})

	t.Run("get passenger books (wrong: different tenant)", func(t *testing.T) {

		books, err := Routines.BookController.GetPassengerBooks(ctxAnotherTenant, &pb.GetPassengerBooksRequest{})
		if err != nil {
			t.Fatalf("expected no error but got: %v", err)
		}
		if len(books.Books) != 0 {
			t.Errorf("expected no books but got: %v", books)
		}
	})

	t.Run("get passenger books (right)", func(t *testing.T) {

		books, err := Routines.BookController.GetPassengerBooks(ctxPassenger, &pb.GetPassengerBooksRequest{})
		if err != nil {
			t.Fatalf("failed to get passenger books: %v", err)
		}

		if len(books.Books) == 0 {
			t.Error("expected at least one book")
		}
		if books.Message != "books retrieved successfully" {
			t.Errorf("expected message 'books retrieved successfully' but got: %v", books.Message)
		}
	})

	t.Run("get trip books (wrong: user has no permission)", func(t *testing.T) {

		_, err := Routines.BookController.GetTripBooks(ctxAttacker, &pb.GetTripBooksRequest{TripId: trip.Id})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = PermissionDenied desc = you are not allowed to view this trip's books" {
			t.Errorf("expected error 'rpc error: code = PermissionDenied desc = you are not allowed to view this trip's books' but got: %v", err.Error())
		}
	})

	t.Run("get trip books (wrong: trip id missing)", func(t *testing.T) {

		_, err := Routines.BookController.GetTripBooks(ctxDriver, &pb.GetTripBooksRequest{TripId: ""})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = trip id is required" {
			t.Errorf("expected error 'rpc error: code = InvalidArgument desc = trip id is required' but got: %v", err.Error())
		}
	})

	t.Run("get trip books (wrong: trip not found)", func(t *testing.T) {

		_, err := Routines.BookController.GetTripBooks(ctxDriver, &pb.GetTripBooksRequest{TripId: "wrong-trip-id"})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = trip not found" {
			t.Errorf("expected error 'rpc error: code = NotFound desc = trip not found' but got: %v", err.Error())
		}
	})

	t.Run("get trip books (right)", func(t *testing.T) {

		books, err := Routines.BookController.GetTripBooks(ctxDriver, &pb.GetTripBooksRequest{TripId: trip.Id})
		if err != nil {
			t.Fatalf("failed to get trip books: %v", err)
		}

		// Assertions
		if len(books.Books) == 0 {
			t.Error("expected at least one book")
		}
	})

	t.Run("process book (wrong: extraneous owner)", func(t *testing.T) {
		err := Routines.ProcessBook(ctxAttacker, *trip, "CONFIRMED", "passenger")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = PermissionDenied desc = the current user is not the owner of the trip (tenant='spoke8', driver='admin')" {
			t.Fatalf("expected error: 'rpc error: code = PermissionDenied desc = the current user is not the owner of the trip (tenant='spoke8', driver='admin')' but got: %v", err)
		}
	})

	t.Run("process book (wrong: trip does not exist)", func(t *testing.T) {

		wrongTrip := pb.Trip{Id: "wrong-trip-id"}
		err := Routines.ProcessBook(ctxDriver, wrongTrip, "CONFIRMED", "admin")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = passenger book request not found" {
			t.Fatalf("expected error: 'rpc error: code = NotFound desc = passenger book request not found' but got: %v", err)
		}
	})

	t.Run("process book (wrong: status invalid)", func(t *testing.T) {

		err := Routines.ProcessBook(ctxDriver, *trip, "INVALID", "passenger")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = invalid book status: 'INVALID', (accepted: [CONFIRMED DENIED])" {
			t.Fatalf("expected error: 'rpc error: code = InvalidArgument desc = invalid book status: 'INVALID', (accepted: [CONFIRMED DENIED])' but got: %v", err)
		}
	})

	t.Run("process book (wrong: user not authenticated)", func(t *testing.T) {
		err := Routines.ProcessBook(ctxNotAuthenticated, *trip, "DENIED", "")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Fatalf("expected error: 'rpc error: code = Unauthenticated desc = user not authenticated' but got: %v", err)
		}
	})

	t.Run("process book (wrong: trip not found)", func(t *testing.T) {
		wrongTrip := pb.Trip{Id: "wrong-trip-id"}
		err := Routines.ProcessBook(ctxDriver, wrongTrip, "DENIED", "admin")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = passenger book request not found" {
			t.Errorf("expected error 'rpc error: code = NotFound desc = passenger book request not found' but got: %v", err.Error())
		}
	})

	t.Run("process book (right - 'DENIED')", func(t *testing.T) {

		if err := Routines.ProcessBook(ctxDriver, *trip, "DENIED", "passenger"); err != nil {
			t.Fatalf("failed to process book: %v", err)
		}
	})

	t.Run("process book (right - 'CONFIRMED')", func(t *testing.T) {

		if err := Routines.ProcessBook(ctxDriver, *trip, "CONFIRMED", "passenger"); err != nil {
			t.Fatalf("failed to process book: %v", err)
		}
	})

	t.Run("delete book (wrong: attacker attempt)", func(t *testing.T) {

		if err := Routines.DeleteBook(ctxAttacker, *trip, "CANCELLED"); err == nil {
			t.Fatalf("expected error but got none")
		}
	})

	t.Run("delete book (wrong: book not exist)", func(t *testing.T) {
		err := Routines.DeleteBook(ctxAttacker, *trip, "PENDING")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = passenger book request not found" {
			t.Fatalf("expected error: 'rpc error: code = NotFound desc = passenger book request not found' but got: %v", err)
		}
	})

	t.Run("process book (wrong: user not authenticated)", func(t *testing.T) {
		err := Routines.DeleteBook(ctxNotAuthenticated, *trip, "PENDING")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Fatalf("expected error: 'rpc error: code = Unauthenticated desc = user not authenticated' but got: %v", err)
		}
	})

	t.Run("delete book (right)", func(t *testing.T) {
		if err := Routines.DeleteBook(ctxPassenger, *trip, "CONFIRMED"); err != nil {
			t.Fatalf("failed to delete book: %v", err)
		}
	})

	// concurrent tests

	var resultTrip *pb.Trip
	var err error
	t.Run("multiple bookings for same trip (different passengers)", func(t *testing.T) {
		// Create a fresh trip for this scenario
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		resultTrip, err = Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 4, departureDate, arrivalDate)
		if err != nil {
			t.Fatalf("failed to create trip: %v", err)
		}

		// Passenger A books 2 seats
		if err := Routines.CreateBook(ctxPassenger, *resultTrip, 2, "passenger", "PENDING"); err != nil {
			t.Fatalf("Passenger A failed to create book: %v", err)
		}

		// Passenger B books 1 seat
		if err := Routines.CreateBook(ctxAttacker, *resultTrip, 1, "attacker", "PENDING"); err != nil {
			t.Fatalf("Passenger B failed to create book: %v", err)
		}

		// Verify passenger books retrieval
		books, err := Routines.BookController.GetTripBooks(ctxDriver, &pb.GetTripBooksRequest{TripId: resultTrip.Id})
		if err != nil {
			t.Fatalf("failed to get trip books: %v", err)
		}
		if len(books.Books) != 2 {
			t.Errorf("expected 2 bookings, got %d", len(books.Books))
		}
	})

	t.Run("can't exhaust booking with pending book requests", func(t *testing.T) {
		// Create a fresh trip with 3 seats
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		resultTrip, err = Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 2, departureDate, arrivalDate)
		if err != nil {
			t.Fatalf("failed to create trip: %v", err)
		}

		// Passenger A books 2 seats
		if err := Routines.CreateBook(ctxPassenger, *resultTrip, 2, "passenger", "PENDING"); err != nil {
			t.Fatalf("Passenger A failed to create book: %v", err)
		}

		// Passenger B books 1 seat
		if err := Routines.CreateBook(ctxAttacker, *resultTrip, 1, "attacker", "PENDING"); err != nil {
			t.Fatalf("Passenger B failed to create book: %v", err)
		}

		err := Routines.CreateBook(ctxPassenger2, *resultTrip, 6, "passenger2", "PENDING")
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = not enough available seats for booking" {
			t.Fatalf("expected error: 'rpc error: code = InvalidArgument desc = not enough available seats for booking' but got: %v", err)
		}
	})

	t.Run("delete and rebook", func(t *testing.T) {
		// Create a fresh trip with 2 seats
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		resultTrip, err := Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 2, departureDate, arrivalDate)
		if err != nil {
			t.Fatalf("failed to create trip: %v", err)
		}

		// Passenger A books 2 seats
		if err := Routines.CreateBook(ctxPassenger, *resultTrip, 2, "passenger", "PENDING"); err != nil {
			t.Fatalf("Passenger A failed to create book: %v", err)
		}

		// Passenger A deletes booking
		if err := Routines.DeleteBook(ctxPassenger, *resultTrip, "PENDING"); err != nil {
			t.Fatalf("Passenger A failed to delete book: %v", err)
		}

		// Passenger A books again after delete
		if err := Routines.CreateBook(ctxPassenger, *resultTrip, 1, "passenger", "PENDING"); err != nil {
			t.Fatalf("Passenger A failed to rebook after delete: %v", err)
		}
	})

	t.Run("process already confirmed book", func(t *testing.T) {
		// Create book, confirm it, then try to process again
		if err := Routines.ProcessBook(ctxDriver, *trip, "CONFIRMED", "passenger"); err == nil {
			t.Fatalf("expected error when processing already confirmed book")
		}
		if err := Routines.ProcessBook(ctxDriver, *trip, "CONFIRMED", "passenger"); err == nil {
			t.Fatalf("expected error when processing already confirmed book")
		}
	})

	t.Run("process book for cancelled trip", func(t *testing.T) {
		// Create trip, create book, cancel trip, then try to process book
		departureDate := time.Now().Add(72 * time.Hour)
		arrivalDate := time.Now().Add(78 * time.Hour)
		cancelledTrip, err := Routines.CreateTrip(ctxDriver, *vehicle,
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
			pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "End Point"}, 2, departureDate, arrivalDate)
		if err != nil {
			t.Fatalf("failed to create cancelled trip: %v", err)
		}

		if err := Routines.CreateBook(ctxPassenger, *cancelledTrip, 1, "passenger", "PENDING"); err != nil {
			t.Fatalf("failed to create book for cancelled trip: %v", err)
		}

		err = Routines.ProcessBook(ctxDriver, *cancelledTrip, "CONFIRMED", "passenger")
		if err == nil {
			t.Fatalf("expected error when processing book for cancelled trip")
		}
	})
}
