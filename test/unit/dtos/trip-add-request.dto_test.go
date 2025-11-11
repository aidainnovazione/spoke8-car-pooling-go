package dtos_test

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func makeValidModel() *models.AddTripRequestModel {
	return &models.AddTripRequestModel{
		From:          models.Location{Lat: 1.1, Lon: 2.2},
		To:            models.Location{Lat: 3.3, Lon: 4.4},
		DepartureDate: time.Now(),
		ArrivalDate:   time.Now().Add(2 * time.Hour),
		Status:        models.TripStatus("ONGOING"),
		IntermediateStops: []models.Stop{
			{
				Location:        models.Location{Lat: 5.5, Lon: 6.6},
				ArrivalDateTime: time.Now().Add(1 * time.Hour),
				ArrivalDelay:    5,
				DepartureDate:   time.Now().Add(1*time.Hour + 10*time.Minute),
				DepartureDelay:  10,
				StopSequence:    1,
			},
		},
		Vehicle:        "vehicle-123",
		AvailableSeats: 3,
		Price:          100,
		Rules: []string{
			"IsSmokeAllowed",
		},
	}
}

func makeValidPayload() *pb.AddTripRequest {
	return &pb.AddTripRequest{
		From:          &pb.Location{Lat: 1.1, Lon: 2.2, DisplayName: "Start Point"},
		To:            &pb.Location{Lat: 3.3, Lon: 4.4, DisplayName: "End Point"},
		DepartureDate: timestamppb.New(time.Now().Add(2 * time.Minute)),
		ArrivalDate:   timestamppb.New(time.Now().Add(2 * time.Hour)),
		IntermediateStops: []*pb.Stop{
			{
				Location:          &pb.Location{Lat: 1.1, Lon: 2.2, DisplayName: "Start Point"},
				ArrivalDateTime:   timestamppb.New(time.Now().Add(1 * time.Hour)),
				ArrivalDelay:      5,
				DepartureDateTime: timestamppb.New(time.Now().Add(1*time.Hour + 10*time.Minute)),
				DepartureDelay:    10,
				StopSequence:      1,
			},
			{
				Location:          &pb.Location{Lat: 3.3, Lon: 4.4, DisplayName: "End Point"},
				ArrivalDateTime:   timestamppb.New(time.Now().Add(1 * time.Hour)),
				ArrivalDelay:      5,
				DepartureDateTime: timestamppb.New(time.Now().Add(1*time.Hour + 10*time.Minute)),
				DepartureDelay:    10,
				StopSequence:      2,
			},
		},
		VehicleId:      "vehicle-123",
		AvailableSeats: 3,
		Price:          100,
		Rules: []string{
			"IsSmokeAllowed",
			"IsLuggageAllowed",
		},
	}
}

func TestTripAddRequestDtoToModel_NilPayload(t *testing.T) {
	dto := &dtos.AddTripRequestDTO{}
	model := dto.ToModel()
	if model != nil {
		t.Error("expected model to be nil")
	}
}

func TestTripAddRequestDtoToModel_ValidPayload(t *testing.T) {
	payload := makeValidPayload()
	dto := &dtos.AddTripRequestDTO{AddTripRequest: payload}
	model := dto.ToModel()
	if model == nil {
		t.Fatal("expected model to be set")
	}
	if model.From.Lat != payload.From.Lat {
		t.Error("From.Lat mismatch")
	}
	if model.From.DisplayName != payload.From.DisplayName {
		t.Error("From.DisplayName mismatch")
	}
	if model.To.Lon != payload.To.Lon {
		t.Error("To.Lon mismatch")
	}
	if model.To.DisplayName != payload.To.DisplayName {
		t.Error("To.DisplayName mismatch")
	}
	if len(model.IntermediateStops)-2 != len(payload.IntermediateStops) {
		t.Error("IntermediateStops length mismatch")
	}
}

func TestTripAddRequestDtoValidate_AllValid(t *testing.T) {
	dto := &dtos.AddTripRequestDTO{AddTripRequest: makeValidPayload()}
	err := dto.Validate()
	if err != nil {
		t.Errorf("expected no error, got %v (departure)", err)
	}
}

func TestTripAddRequestDtoValidate_MissingPayload(t *testing.T) {
	dto := &dtos.AddTripRequestDTO{}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("expected InvalidArgument error for missing payload")
	}
}

func TestTripAddRequestDtoValidate_MissingFromOrTo(t *testing.T) {
	payload := makeValidPayload()
	payload.From = nil
	dto := &dtos.AddTripRequestDTO{AddTripRequest: payload}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("expected InvalidArgument error for missing From")
	}
	payload.From = &pb.Location{Lat: 1.1, Lon: 2.2}
	payload.To = nil
	err = dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("expected InvalidArgument error for missing To")
	}
}

func TestTripAddRequestDtoValidate_MissingDates(t *testing.T) {
	payload := makeValidPayload()
	payload.DepartureDate = nil
	dto := &dtos.AddTripRequestDTO{AddTripRequest: payload}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("expected InvalidArgument error for missing DepartureDate")
	}
	payload.DepartureDate = timestamppb.New(time.Now())
	payload.ArrivalDate = nil
	err = dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("expected InvalidArgument error for missing ArrivalDate")
	}
}

func TestTripAddRequestDtoValidate_MissingVehicleId(t *testing.T) {
	payload := makeValidPayload()
	payload.VehicleId = ""
	dto := &dtos.AddTripRequestDTO{AddTripRequest: payload}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("expected InvalidArgument error for missing VehicleId")
	}
}

func TestTripAddRequestDtoValidate_NegativeSeatsOrPrice(t *testing.T) {
	payload := makeValidPayload()
	payload.AvailableSeats = -1
	dto := &dtos.AddTripRequestDTO{AddTripRequest: payload}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("expected InvalidArgument error for negative AvailableSeats")
	}
	payload.AvailableSeats = 3
	payload.Price = -10
	err = dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("expected InvalidArgument error for negative Price")
	}
}
