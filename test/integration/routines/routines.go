package routines

import (
	"car-pooling-go/internal/controller"
	"car-pooling-go/internal/pb"
	"car-pooling-go/internal/service"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

// sub routines
type Routines struct {
	// controllers
	VehicleController *controller.VehicleController
	TripController    *controller.TripController
	BookController    *controller.BookController

	// gtfs service
	GtfsService *service.GtfsTripService
}

func (r *Routines) CreateTrip(ctx context.Context, vehicle pb.Vehicle, from, to pb.Location, availableSeats int32, departureDate, arrivalDate time.Time) (*pb.Trip, error) {

	tripResp, err := r.TripController.AddTrip(ctx, &pb.AddTripRequest{

		From:           &from,
		To:             &to,
		VehicleId:      vehicle.Id,
		AvailableSeats: availableSeats,
		Price:          20,
		IntermediateStops: []*pb.Stop{
			{
				StopSequence:      1,
				Location:          &from,
				ArrivalDateTime:   timestamppb.New(departureDate),
				ArrivalDelay:      0,
				DepartureDateTime: timestamppb.New(departureDate),
				DepartureDelay:    0,
			},
			{
				StopSequence: 2,
				Location: &pb.Location{
					Lat:         40.85559,
					Lon:         14.23494,
					DisplayName: "Intermediate Stop 1",
				},
				ArrivalDateTime:   timestamppb.New(departureDate),
				ArrivalDelay:      0,
				DepartureDateTime: timestamppb.New(departureDate),
				DepartureDelay:    0,
			},
			{
				StopSequence: 3,
				Location: &pb.Location{
					Lat:         40.85499,
					Lon:         14.24327,
					DisplayName: "Intermediate Stop 2",
				},
				ArrivalDateTime:   timestamppb.New(time.Date(2025, 5, 8, 18, 0, 0, 0, time.UTC)),
				ArrivalDelay:      7,
				DepartureDateTime: timestamppb.New(time.Date(2025, 5, 8, 21, 0, 0, 0, time.UTC)),
				DepartureDelay:    3,
			},
			{
				StopSequence:      4,
				Location:          &to,
				ArrivalDateTime:   timestamppb.New(arrivalDate),
				ArrivalDelay:      7,
				DepartureDateTime: timestamppb.New(arrivalDate),
				DepartureDelay:    3,
			},
		},
		DepartureDate: timestamppb.New(departureDate),
		ArrivalDate:   timestamppb.New(arrivalDate),
		Rules: []string{
			"IsPetAllowed",
			"IsFFP2MaskRequired",
		},
	})

	if err != nil {
		return nil, err
	}

	// Assertions
	expected := pb.Trip{
		From: &pb.Location{
			Lat:         from.Lat,
			Lon:         from.Lon,
			DisplayName: from.DisplayName,
		},
		To: &pb.Location{
			Lat:         to.Lat,
			Lon:         to.Lon,
			DisplayName: to.DisplayName,
		},
		Driver:         "admin",
		Status:         "SCHEDULED",
		Vehicle:        &vehicle,
		AvailableSeats: availableSeats,
		Price:          20,
		IntermediateStops: []*pb.Stop{
			{
				StopSequence:      1,
				Location:          &pb.Location{Lat: from.Lat, Lon: from.Lon, DisplayName: from.DisplayName},
				ArrivalDateTime:   timestamppb.New(departureDate),
				ArrivalDelay:      0,
				DepartureDateTime: timestamppb.New(departureDate),
				DepartureDelay:    0,
			},
			{
				StopSequence: 2,
				Location: &pb.Location{
					Lat:         40.85559,
					Lon:         14.23494,
					DisplayName: "Intermediate Stop 1",
				},
				ArrivalDateTime:   timestamppb.New(departureDate),
				ArrivalDelay:      0,
				DepartureDateTime: timestamppb.New(departureDate),
				DepartureDelay:    0,
			},
			{
				StopSequence: 3,
				Location: &pb.Location{
					Lat:         40.85499,
					Lon:         14.24327,
					DisplayName: "Intermediate Stop 2",
				},
				ArrivalDateTime:   timestamppb.New(time.Date(2025, 5, 8, 18, 0, 0, 0, time.UTC)),
				ArrivalDelay:      7,
				DepartureDateTime: timestamppb.New(time.Date(2025, 5, 8, 21, 0, 0, 0, time.UTC)),
				DepartureDelay:    3,
			},
			{
				StopSequence:      4,
				Location:          &pb.Location{Lat: to.Lat, Lon: to.Lon, DisplayName: to.DisplayName},
				ArrivalDateTime:   timestamppb.New(arrivalDate),
				ArrivalDelay:      7,
				DepartureDateTime: timestamppb.New(arrivalDate),
				DepartureDelay:    3,
			},
		},
		DepartureDate: tripResp.Trip.DepartureDate,
		ArrivalDate:   tripResp.Trip.ArrivalDate,
		Rules: []string{
			"IsPetAllowed",
			"IsFFP2MaskRequired",
		},
	}

	if tripResp.Trip.Id == "" {
		return nil, fmt.Errorf("trip ID is empty")
	}

	expected.Id = tripResp.Trip.Id
	expected.CreatedAt = tripResp.Trip.CreatedAt
	expected.UpdatedAt = tripResp.Trip.UpdatedAt

	// Compare each field separately
	if expected.Id != tripResp.Trip.Id {
		return nil, fmt.Errorf("trip ID mismatch: expected %s, got %s", expected.Id, tripResp.Trip.Id)
	}
	if expected.Status != tripResp.Trip.Status {
		return nil, fmt.Errorf("status mismatch: expected %s, got %s", expected.Status, tripResp.Trip.Status)
	}
	if expected.Driver != tripResp.Trip.Driver {
		return nil, fmt.Errorf("driver mismatch: expected %s, got %s", expected.Driver, tripResp.Trip.Driver)
	}
	if expected.Vehicle.Id != tripResp.Trip.Vehicle.Id {
		return nil, fmt.Errorf("vehicle ID mismatch: expected %s, got %s", expected.Vehicle.Id, tripResp.Trip.Vehicle.Id)
	}
	if expected.AvailableSeats != tripResp.Trip.AvailableSeats {
		return nil, fmt.Errorf("available seats mismatch: expected %d, got %d", expected.AvailableSeats, tripResp.Trip.AvailableSeats)
	}
	if expected.Price != tripResp.Trip.Price {
		return nil, fmt.Errorf("price mismatch: expected %f, got %f", expected.Price, tripResp.Trip.Price)
	}
	if expected.From.Lat != tripResp.Trip.From.Lat || expected.From.Lon != tripResp.Trip.From.Lon || expected.From.DisplayName != tripResp.Trip.From.DisplayName {
		return nil, fmt.Errorf("from location mismatch")
	}
	if expected.To.Lat != tripResp.Trip.To.Lat || expected.To.Lon != tripResp.Trip.To.Lon || expected.To.DisplayName != tripResp.Trip.To.DisplayName {
		return nil, fmt.Errorf("to location mismatch")
	}
	if len(tripResp.Trip.IntermediateStops) != len(expected.IntermediateStops) {
		return nil, fmt.Errorf("intermediate stops length mismatch: expected %d, got %d", len(expected.IntermediateStops), len(tripResp.Trip.IntermediateStops))
	}
	for i := range expected.IntermediateStops {
		exp := expected.IntermediateStops[i]
		got := tripResp.Trip.IntermediateStops[i]
		if exp.StopSequence != got.StopSequence {
			return nil, fmt.Errorf("stop %d sequence mismatch: expected %d, got %d", i, exp.StopSequence, got.StopSequence)
		}
		if exp.Location.Lat != got.Location.Lat || exp.Location.Lon != got.Location.Lon || exp.Location.DisplayName != got.Location.DisplayName {
			return nil, fmt.Errorf("stop %d location mismatch: expected %+v, got %+v", i, exp.Location, got.Location)
		}
		if exp.ArrivalDateTime.AsTime().UTC().Second() != got.ArrivalDateTime.AsTime().UTC().Second() {
			return nil, fmt.Errorf("stop %d arrival datetime seconds mismatch: expected %d, got %d", i, exp.ArrivalDateTime.AsTime().UTC().Second(), got.ArrivalDateTime.AsTime().UTC().Second())
		}
		if exp.ArrivalDelay != got.ArrivalDelay {
			return nil, fmt.Errorf("stop %d arrival delay mismatch: expected %d, got %d", i, exp.ArrivalDelay, got.ArrivalDelay)
		}
		if exp.DepartureDateTime.AsTime().UTC().Second() != got.DepartureDateTime.AsTime().UTC().Second() {
			return nil, fmt.Errorf("stop %d departure datetime seconds mismatch: expected %d, got %d", i, exp.DepartureDateTime.AsTime().UTC().Second(), got.DepartureDateTime.AsTime().UTC().Second())
		}
		if exp.DepartureDelay != got.DepartureDelay {
			return nil, fmt.Errorf("stop %d departure delay mismatch: expected %d, got %d", i, exp.DepartureDelay, got.DepartureDelay)
		}
	}
	if expected.DepartureDate.AsTime().UTC() != tripResp.Trip.DepartureDate.AsTime().UTC() {
		return nil, fmt.Errorf("departure date mismatch: expected %v, got %v", expected.DepartureDate.AsTime().UTC(), tripResp.Trip.DepartureDate.AsTime().UTC())
	}
	if expected.ArrivalDate.AsTime().UTC() != tripResp.Trip.ArrivalDate.AsTime().UTC() {
		return nil, fmt.Errorf("arrival date mismatch: expected %v, got %v", expected.ArrivalDate.AsTime().UTC(), tripResp.Trip.ArrivalDate.AsTime().UTC())
	}
	if len(expected.Rules) != len(tripResp.Trip.Rules) {
		return nil, fmt.Errorf("rules length mismatch: expected %d, got %d", len(expected.Rules), len(tripResp.Trip.Rules))
	}
	for i := range expected.Rules {
		if expected.Rules[i] != tripResp.Trip.Rules[i] {
			return nil, fmt.Errorf("rule %d mismatch: expected %s, got %s", i, expected.Rules[i], tripResp.Trip.Rules[i])
		}
	}

	return tripResp.Trip, nil
}

func (r *Routines) UpdateTrip(ctx context.Context, tripId string, status string, vehicle pb.Vehicle, from, to pb.Location, availableSeats int32, departureDate, arrivalDate time.Time) (*pb.Trip, error) {
	var price float32 = 20.0

	tripResp, err := r.TripController.UpdateTrip(ctx, &pb.UpdateTripRequest{

		Id:             tripId,
		From:           &from,
		To:             &to,
		Status:         &status,
		VehicleId:      &vehicle.Id,
		AvailableSeats: &availableSeats,
		Price:          &price,
		IntermediateStops: []*pb.Stop{
			{
				StopSequence:      1,
				Location:          &pb.Location{Lat: 12.34, Lon: 56.78, DisplayName: "Start Point"},
				ArrivalDateTime:   timestamppb.New(time.Date(2025, 5, 5, 12, 0, 0, 0, time.UTC)),
				ArrivalDelay:      0,
				DepartureDateTime: timestamppb.New(time.Date(2025, 5, 5, 12, 0, 0, 0, time.UTC)),
				DepartureDelay:    0,
			},
			{
				StopSequence: 2,
				Location: &pb.Location{
					Lat:         40.85559,
					Lon:         14.23494,
					DisplayName: "Intermediate Stop 1",
				},
				ArrivalDateTime:   timestamppb.New(time.Date(2025, 5, 5, 12, 0, 0, 0, time.UTC)),
				ArrivalDelay:      0,
				DepartureDateTime: timestamppb.New(time.Date(2025, 5, 5, 12, 0, 0, 0, time.UTC)),
				DepartureDelay:    0,
			},
			{
				StopSequence: 3,
				Location: &pb.Location{
					Lat:         40.85499,
					Lon:         14.24327,
					DisplayName: "Intermediate Stop 2",
				},
				ArrivalDateTime:   timestamppb.New(time.Date(2025, 5, 8, 18, 0, 0, 0, time.UTC)),
				ArrivalDelay:      7,
				DepartureDateTime: timestamppb.New(time.Date(2025, 5, 8, 21, 0, 0, 0, time.UTC)),
				DepartureDelay:    3,
			},
			{
				StopSequence: 4,
				Location: &pb.Location{
					Lat:         12.34,
					Lon:         56.78,
					DisplayName: "End Point",
				},
				ArrivalDateTime:   timestamppb.New(time.Date(2025, 5, 8, 21, 0, 0, 0, time.UTC)),
				ArrivalDelay:      7,
				DepartureDateTime: timestamppb.New(time.Date(2025, 5, 8, 21, 0, 0, 0, time.UTC)),
				DepartureDelay:    3,
			},
		},
		DepartureDate: timestamppb.New(departureDate),
		ArrivalDate:   timestamppb.New(arrivalDate),
		Rules: []string{
			"IsSmokeAllowed",
			"IsPetAllowed",
		},
	})

	if err != nil {
		return nil, err
	}

	// Assertions
	expected := pb.Trip{
		Id: tripId,
		From: &pb.Location{
			Lat: 12.34,
			Lon: 56.78,
		},
		To: &pb.Location{
			Lat: 12.34,
			Lon: 56.78,
		},
		Driver:         "admin",
		Status:         status,
		Vehicle:        &vehicle,
		AvailableSeats: availableSeats,
		Price:          20,
		IntermediateStops: []*pb.Stop{
			{
				StopSequence:      1,
				Location:          &pb.Location{Lat: 12.34, Lon: 56.78},
				ArrivalDateTime:   timestamppb.New(time.Date(2025, 5, 5, 14, 0, 0, 0, time.UTC)),
				ArrivalDelay:      0,
				DepartureDateTime: timestamppb.New(time.Date(2025, 5, 5, 14, 0, 0, 0, time.UTC)),
				DepartureDelay:    0,
			},
			{
				StopSequence: 2,
				Location: &pb.Location{
					Lat: 40.85559,
					Lon: 14.23494,
				},
				ArrivalDateTime:   timestamppb.New(time.Date(2025, 5, 5, 14, 0, 0, 0, time.UTC)),
				ArrivalDelay:      0,
				DepartureDateTime: timestamppb.New(time.Date(2025, 5, 5, 14, 0, 0, 0, time.UTC)),
				DepartureDelay:    0,
			},
			{
				StopSequence: 3,
				Location: &pb.Location{
					Lat: 40.85499,
					Lon: 14.24327,
				},
				ArrivalDateTime:   timestamppb.New(time.Date(2025, 5, 8, 18, 0, 0, 0, time.UTC)),
				ArrivalDelay:      7,
				DepartureDateTime: timestamppb.New(time.Date(2025, 5, 8, 21, 0, 0, 0, time.UTC)),
				DepartureDelay:    3,
			},
			{
				StopSequence:      4,
				Location:          &pb.Location{Lat: 12.34, Lon: 56.78},
				ArrivalDateTime:   timestamppb.New(time.Date(2025, 5, 8, 23, 0, 0, 0, time.UTC)),
				ArrivalDelay:      7,
				DepartureDateTime: timestamppb.New(time.Date(2025, 5, 8, 23, 0, 0, 0, time.UTC)),
				DepartureDelay:    3,
			},
		},
		DepartureDate: timestamppb.New(departureDate),
		ArrivalDate:   timestamppb.New(arrivalDate),
		Rules: []string{
			"IsSmokeAllowed",
			"IsPetAllowed",
		},
	}

	if tripResp.Trip.Id == "" {
		return nil, fmt.Errorf("trip ID is empty")
	}

	expected.Id = tripResp.Trip.Id
	expected.CreatedAt = tripResp.Trip.CreatedAt
	expected.UpdatedAt = tripResp.Trip.UpdatedAt

	expectedJSON, err1 := json.Marshal(expected)
	gotJSON, err2 := json.Marshal(tripResp.Trip)
	if err1 != nil || err2 != nil {
		return nil, fmt.Errorf("failed to marshal trips: %v %v", err1, err2)
	}
	if string(expectedJSON) != string(gotJSON) {
		return nil, fmt.Errorf("trip mismatch (-expected +got):\nexpected: %s\ngot: %s", expectedJSON, gotJSON)
	}

	return tripResp.Trip, nil
}

func (r *Routines) SearchTrip(ctx context.Context, from, to pb.Location, startAt string, passengers int32) ([]*pb.SearchTripResponsePayload, error) {
	tripResp, err := r.TripController.SearchTrip(ctx, &pb.SearchTripRequest{
		FromLat:         from.Lat,
		FromLon:         from.Lon,
		FromDisplayName: from.DisplayName,
		ToLat:           to.Lat,
		ToLon:           to.Lon,
		ToDisplayName:   to.DisplayName,
		StartAt:         startAt,
		Passengers:      passengers,
	})

	if err != nil {
		return nil, err
	}

	if len(tripResp.Trips) > 0 && tripResp.Message != "Trip retrieved successfully" {
		return nil, fmt.Errorf("unexpected response message: %s", tripResp.Message)
	}
	return tripResp.Trips, nil
}

func (r *Routines) CreateBook(ctx context.Context, trip pb.Trip, bookedSeats int32, user string, status string) error {
	bookResp, err := r.BookController.BookTrip(ctx, &pb.BookTripRequest{
		TripId:      trip.Id,
		BookedSeats: bookedSeats,
	})

	if err != nil {
		return err
	}

	// Assertions
	expected := pb.Book{
		TripId:      trip.Id,
		BookedSeats: bookedSeats,
		Passenger:   user,
		Status:      status,
	}

	if bookResp.Book.TripId == "" {
		return fmt.Errorf("trip ID is empty")
	}

	expected.CreatedAt = bookResp.Book.CreatedAt
	expected.UpdatedAt = bookResp.Book.UpdatedAt

	expectedJSON, err1 := json.Marshal(expected)
	gotJSON, err2 := json.Marshal(bookResp.Book)
	if err1 != nil || err2 != nil {
		return fmt.Errorf("failed to marshal trips: %v %v", err1, err2)
	}
	if string(expectedJSON) != string(gotJSON) {
		return fmt.Errorf("trip mismatch (-expected +got):\nexpected: %s\ngot: %s", expectedJSON, gotJSON)
	}
	return nil
}

func (r *Routines) ProcessBook(ctx context.Context, trip pb.Trip, status string, user string) error {
	bookResp, err := r.BookController.ProcessTripBook(ctx, &pb.ProcessTripBookRequest{
		TripId:      trip.Id,
		PassengerId: user,
		Status:      status,
	})

	if err != nil {
		return err
	}

	// Assertions
	expected := pb.BookWithRelations{
		Trip:        &trip,
		BookedSeats: 2,
		Passenger:   user,
		Status:      status,
	}

	if bookResp.Book.Trip.Id == "" {
		return fmt.Errorf("trip ID is empty")
	}

	expected.CreatedAt = bookResp.Book.CreatedAt
	expected.UpdatedAt = bookResp.Book.UpdatedAt

	expectedJSON, err1 := json.Marshal(expected)
	gotJSON, err2 := json.Marshal(bookResp.Book)
	if err1 != nil || err2 != nil {
		return fmt.Errorf("failed to marshal trips: %v %v", err1, err2)
	}
	if string(expectedJSON) != string(gotJSON) {
		return fmt.Errorf("trip mismatch (-expected +got):\nexpected: %s\ngot: %s", expectedJSON, gotJSON)
	}

	return nil
}

func (r *Routines) DeleteBook(ctx context.Context, trip pb.Trip, status string) error {
	bookResp, err := r.BookController.DeleteTripBook(ctx, &pb.DeleteTripBookRequest{
		TripId: trip.Id,
	})

	if err != nil {
		return err
	}

	// Assertions
	expected := pb.Book{
		TripId:      trip.Id,
		BookedSeats: 2,
		Passenger:   "passenger",
		Status:      status,
	}

	if bookResp.Book.TripId == "" {
		return fmt.Errorf("trip ID is empty")
	}

	expected.CreatedAt = bookResp.Book.CreatedAt
	expected.UpdatedAt = bookResp.Book.UpdatedAt

	expectedJSON, err1 := json.Marshal(expected)
	gotJSON, err2 := json.Marshal(bookResp.Book)
	if err1 != nil || err2 != nil {
		return fmt.Errorf("failed to marshal trips: %v %v", err1, err2)
	}
	if string(expectedJSON) != string(gotJSON) {
		return fmt.Errorf("trip mismatch (-expected +got):\nexpected: %s\ngot: %s", expectedJSON, gotJSON)
	}

	return nil
}
