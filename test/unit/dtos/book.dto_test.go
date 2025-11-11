package dtos_test

import (
	"testing"
	"time"

	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestBookDTO_FromModelWithRelations_NilModel(t *testing.T) {
	dto := &dtos.BookDTO{}
	dto.FromModelWithRelations(nil)
	if dto.BookWithRelations != nil {
		t.Errorf("expected BookWithRelations to be nil")
	}
}

func TestBookDTO_FromModelWithRelations(t *testing.T) {
	now := time.Now()
	model := &models.BookWithRelations{
		Passenger:   "John",
		Trip:        models.Trip{Id: "1", Driver: "Alice"},
		Status:      models.BookStatus("CONFIRMED"),
		BookedSeats: 2,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	dto := &dtos.BookDTO{}
	dto.FromModelWithRelations(model)
	if dto.BookWithRelations == nil {
		t.Fatalf("BookWithRelations should not be nil")
	}
	if dto.BookWithRelations.Passenger != "John" {
		t.Errorf("expected Passenger to be John, got %s", dto.BookWithRelations.Passenger)
	}
	if dto.BookWithRelations.Status != "CONFIRMED" {
		t.Errorf("expected Status to be CONFIRMED, got %s", dto.BookWithRelations.Status)
	}
	if dto.BookWithRelations.BookedSeats != 2 {
		t.Errorf("expected BookedSeats to be 2, got %d", dto.BookWithRelations.BookedSeats)
	}
	if !dto.BookWithRelations.CreatedAt.AsTime().Equal(now) {
		t.Errorf("expected CreatedAt to match")
	}
	if !dto.BookWithRelations.UpdatedAt.AsTime().Equal(now) {
		t.Errorf("expected UpdatedAt to match")
	}
}

func TestBookDTO_FromModel_NilModel(t *testing.T) {
	dto := &dtos.BookDTO{}
	dto.FromModel(nil)
	if dto.Book != nil {
		t.Errorf("expected Book to be nil")
	}
}

func TestBookDTO_FromModel(t *testing.T) {
	now := time.Now()
	model := &models.Book{
		Passenger:   "Jane",
		TripId:      "42",
		Status:      models.BookStatus("CANCELLED"),
		BookedSeats: 1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	dto := &dtos.BookDTO{}
	dto.FromModel(model)
	if dto.Book == nil {
		t.Fatalf("Book should not be nil")
	}
	if dto.Book.Passenger != "Jane" {
		t.Errorf("expected Passenger to be Jane, got %s", dto.Book.Passenger)
	}
	if dto.Book.TripId != "42" {
		t.Errorf("expected TripId to be 42, got %s", dto.Book.TripId)
	}
	if dto.Book.Status != "CANCELLED" {
		t.Errorf("expected Status to be CANCELLED, got %s", dto.Book.Status)
	}
	if dto.Book.BookedSeats != 1 {
		t.Errorf("expected BookedSeats to be 1, got %d", dto.Book.BookedSeats)
	}
	if !dto.Book.CreatedAt.AsTime().Equal(now) {
		t.Errorf("expected CreatedAt to match")
	}
	if !dto.Book.UpdatedAt.AsTime().Equal(now) {
		t.Errorf("expected UpdatedAt to match")
	}
}

func TestBookDTO_ToModel_NilBook(t *testing.T) {
	dto := &dtos.BookDTO{}
	result := dto.ToModel()
	if result == nil {
		// expected
	} else {
		t.Errorf("expected nil result")
	}
}

func TestBookDTO_ToModel(t *testing.T) {
	now := time.Now()
	dto := &dtos.BookDTO{
		Book: &pb.Book{
			Passenger:   "Bob",
			TripId:      "7",
			Status:      "CONFIRMED",
			BookedSeats: 3,
			CreatedAt:   timestamppb.New(now),
			UpdatedAt:   timestamppb.New(now),
		},
	}
	model := dto.ToModel()
	if model == nil {
		t.Fatalf("model should not be nil")
	}
	if model.Passenger != "Bob" {
		t.Errorf("expected Passenger to be Bob, got %s", model.Passenger)
	}
	if model.TripId != "7" {
		t.Errorf("expected TripId to be 7, got %s", model.TripId)
	}
	if model.Status != models.BookStatus("CONFIRMED") {
		t.Errorf("expected Status to be CONFIRMED, got %s", model.Status)
	}
	if model.BookedSeats != 3 {
		t.Errorf("expected BookedSeats to be 3, got %d", model.BookedSeats)
	}
	if !model.CreatedAt.Equal(now) {
		t.Errorf("expected CreatedAt to match")
	}
	if !model.UpdatedAt.Equal(now) {
		t.Errorf("expected UpdatedAt to match")
	}
}

func TestBookDTO_ToModelWithRelations_NilBookWithRelations(t *testing.T) {
	dto := &dtos.BookDTO{}
	result := dto.ToModelWithRelations()
	if result != nil {
		t.Errorf("expected nil result")
	}
}

func TestBookDTO_ToModelWithRelations(t *testing.T) {
	now := time.Now()
	dto := &dtos.BookDTO{
		BookWithRelations: &pb.BookWithRelations{
			Passenger: "Eve",
			Trip: &pb.Trip{
				Id:      "99",
				Driver:  "Sam",
				From:    &pb.Location{Lat: 12.34, Lon: 56.78},
				To:      &pb.Location{Lat: 15.34, Lon: 58.78},
				Vehicle: &pb.Vehicle{Id: "v1", Make: "Toyota", Model: "RAV4", Year: 2025, Color: "Black", LicensePlate: "AB123CD", Type: "SUV", Seats: 5, FuelType: "PETROIL", Photo: "photo-url", CreatedAt: timestamppb.New(now), UpdatedAt: timestamppb.New(now)},
				IntermediateStops: []*pb.Stop{
					{
						Location:          &pb.Location{Lat: 12.34, Lon: 56.78},
						ArrivalDateTime:   timestamppb.New(now.Add(10 * time.Minute)),
						ArrivalDelay:      5,
						DepartureDateTime: timestamppb.New(now.Add(15 * time.Minute)),
						DepartureDelay:    0,
					},
					{
						Location:          &pb.Location{Lat: 15.34, Lon: 58.78},
						ArrivalDateTime:   timestamppb.New(now.Add(40 * time.Minute)),
						ArrivalDelay:      5,
						DepartureDateTime: timestamppb.New(now.Add(75 * time.Minute)),
						DepartureDelay:    0,
					},
				},
				Status: "ONGOING",
				Price:  20,
				Rules: []string{
					"IsSmokeAllowed", "IsPetAllowed",
				},
			},
			Status:      "CONFIRMED",
			BookedSeats: 4,
			CreatedAt:   timestamppb.New(now),
			UpdatedAt:   timestamppb.New(now),
		},
	}
	model := dto.ToModelWithRelations()
	if model == nil {
		t.Fatalf("model should not be nil")
	}
	if model.Passenger != "Eve" {
		t.Errorf("expected Passenger to be Eve, got %s", model.Passenger)
	}
	if model.Trip.Id != "99" {
		t.Errorf("expected Trip.Id to be 99, got %s", model.Trip.Id)
	}
	if model.Trip.Driver != "Sam" {
		t.Errorf("expected Trip.Driver to be Sam, got %s", model.Trip.Driver)
	}
	if string(model.Status) != "CONFIRMED" {
		t.Errorf("expected Status to be CONFIRMED, got %s", model.Status)
	}
	if model.BookedSeats != 4 {
		t.Errorf("expected BookedSeats to be 4, got %d", model.BookedSeats)
	}
	if !model.CreatedAt.Equal(now) {
		t.Errorf("expected CreatedAt to match")
	}
	if !model.UpdatedAt.Equal(now) {
		t.Errorf("expected UpdatedAt to match")
	}
}
