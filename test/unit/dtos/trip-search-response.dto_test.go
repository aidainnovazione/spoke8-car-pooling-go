package dtos_test

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"reflect"
	"slices"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func mockModel() *models.SearchTripResponseModel {
	return &models.SearchTripResponseModel{
		Id:            "trip123",
		From:          models.Location{Lat: 10.1, Lon: 20.2, DisplayName: "Start Point"},
		To:            models.Location{Lat: 30.3, Lon: 40.4, DisplayName: "End Point"},
		DepartureDate: time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC),
		ArrivalDate:   time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC),
		Status:        models.TripStatus("ACTIVE"),
		IntermediateStops: []models.Stop{
			{
				Location:        models.Location{Lat: 15.5, Lon: 25.5, DisplayName: "Start Stop Point"},
				ArrivalDateTime: time.Date(2024, 6, 1, 11, 0, 0, 0, time.UTC),
				ArrivalDelay:    5,
				DepartureDate:   time.Date(2024, 6, 1, 11, 10, 0, 0, time.UTC),
				DepartureDelay:  2,
				StopSequence:    1,
			},
			{
				Location:        models.Location{Lat: 15.5, Lon: 25.5, DisplayName: "End Stop Point"},
				ArrivalDateTime: time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC),
				ArrivalDelay:    5,
				DepartureDate:   time.Date(2024, 6, 1, 12, 18, 0, 0, time.UTC),
				DepartureDelay:  2,
				StopSequence:    2,
			},
		},
		MatchedFromStop: 1,
		MatchedToStop:   2,
		Driver:          "driver123",
		Vehicle: models.Vehicle{
			Id:           "veh1",
			Make:         "Toyota",
			Model:        "Prius",
			Year:         2020,
			Color:        "Blue",
			LicensePlate: "XYZ111",
			Type:         models.VehicleType("SEDAN"),
			Seats:        4,
			FuelType:     models.FuelType("HYBRID"),
			Ac:           true,
			Photo:        "photo_url",
			UpdatedAt:    time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC),
			CreatedAt:    time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
		},
		Price:          25.5,
		AvailableSeats: 2,
		RemainingSeats: 1,
		Rules: []string{
			"IsPetAllowed",
		},
		CreatedAt: time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC),
	}
}

func TestTripSearchResponseFromModel_NilModel(t *testing.T) {
	dto := &dtos.SearchTripResponseDTO{}
	dto.FromModel(nil)
	if dto.SearchTripResponsePayload != nil {
		t.Error("Expected nil payload for nil model")
	}
}

func TestTripSearchResponseFromModel_ValidModel(t *testing.T) {
	dto := &dtos.SearchTripResponseDTO{}
	model := mockModel()
	dto.FromModel(model)
	if dto.SearchTripResponsePayload == nil {
		t.Fatal("Payload should not be nil")
	}
	if dto.SearchTripResponsePayload.From == nil || dto.SearchTripResponsePayload.To == nil {
		t.Error("expected From and To to be populated")
	}
	if dto.SearchTripResponsePayload.From.Lat != dto.SearchTripResponsePayload.From.Lat {
		t.Errorf("expected From Lat %f, got %f", model.From.Lat, dto.SearchTripResponsePayload.From.Lat)
	}
	if dto.SearchTripResponsePayload.From.Lon != model.From.Lon {
		t.Errorf("expected From Lon %f, got %f", model.From.Lon, dto.SearchTripResponsePayload.From.Lon)
	}
	if dto.SearchTripResponsePayload.From.DisplayName != model.From.DisplayName {
		t.Errorf("expected From DisplayName %s, got %s", model.From.DisplayName, dto.SearchTripResponsePayload.From.DisplayName)
	}
	if dto.SearchTripResponsePayload.To.Lat != dto.SearchTripResponsePayload.To.Lat {
		t.Errorf("expected To Lat %f, got %f", model.To.Lat, dto.SearchTripResponsePayload.To.Lat)
	}
	if dto.SearchTripResponsePayload.To.Lon != model.To.Lon {
		t.Errorf("expected To Lon %f, got %f", model.To.Lon, dto.SearchTripResponsePayload.To.Lon)
	}
	if dto.SearchTripResponsePayload.To.DisplayName != model.To.DisplayName {
		t.Errorf("expected To DisplayName %s, got %s", model.To.DisplayName, dto.SearchTripResponsePayload.To.DisplayName)
	}
	if dto.SearchTripResponsePayload.From.Lat != model.From.Lat || dto.SearchTripResponsePayload.From.Lon != model.From.Lon {
		t.Errorf("Expected From %v, got %v", model.From, dto.SearchTripResponsePayload.From)
	}
	if dto.SearchTripResponsePayload.To.Lat != model.To.Lat || dto.SearchTripResponsePayload.To.Lon != model.To.Lon {
		t.Errorf("Expected To %v, got %v", model.To, dto.SearchTripResponsePayload.To)
	}
	if dto.SearchTripResponsePayload.DepartureDate == nil || dto.SearchTripResponsePayload.ArrivalDate == nil {
		t.Error("Expected DepartureDate and ArrivalDate to be populated")
	}
	if dto.SearchTripResponsePayload.Status != string(model.Status) {
		t.Errorf("Expected Status %s, got %s", model.Status, dto.SearchTripResponsePayload.Status)
	}
	if dto.SearchTripResponsePayload.Driver != model.Driver {
		t.Errorf("Expected Driver %s, got %s", model.Driver, dto.SearchTripResponsePayload.Driver)
	}
	if dto.SearchTripResponsePayload.Id != model.Id {
		t.Errorf("Expected Id %s, got %s", model.Id, dto.SearchTripResponsePayload.Id)
	}
	if len(dto.SearchTripResponsePayload.IntermediateStops) != 0 {
		t.Errorf("Expected 0 stops, got %d", len(dto.SearchTripResponsePayload.IntermediateStops))
	}
	if dto.SearchTripResponsePayload.Vehicle == nil {
		t.Error("Vehicle should not be nil")
	}
	if dto.SearchTripResponsePayload.Price != model.Price {
		t.Errorf("Expected Price %f, got %f", model.Price, dto.SearchTripResponsePayload.Price)
	}
	if dto.SearchTripResponsePayload.AvailableSeats != model.AvailableSeats {
		t.Errorf("Expected AvailableSeats %d, got %d", model.AvailableSeats, dto.SearchTripResponsePayload.AvailableSeats)
	}
	if dto.SearchTripResponsePayload.RemainingSeats != model.RemainingSeats {
		t.Errorf("Expected RemainingSeats %d, got %d", model.RemainingSeats, dto.SearchTripResponsePayload.RemainingSeats)
	}
	if !reflect.DeepEqual(dto.SearchTripResponsePayload.Rules, model.Rules) {
		t.Errorf("Expected Rules %v, got %v", model.Rules, dto.SearchTripResponsePayload.Rules)
	}
	if dto.SearchTripResponsePayload.CreatedAt.AsTime() != model.CreatedAt {
		t.Errorf("Expected CreatedAt %v, got %v", model.CreatedAt, dto.SearchTripResponsePayload.CreatedAt.AsTime())
	}
	if dto.SearchTripResponsePayload.UpdatedAt.AsTime() != model.UpdatedAt {
		t.Errorf("Expected UpdatedAt %v, got %v", model.UpdatedAt, dto.SearchTripResponsePayload.UpdatedAt.AsTime())
	}
}

func TestTripSearchResponseToModel_NilPayload(t *testing.T) {
	dto := &dtos.SearchTripResponseDTO{}
	model := dto.ToModel()
	if model != nil {
		t.Error("Expected nil model for nil payload")
	}
}

func TestTripSearchResponseToModel_NilIntermediateStops(t *testing.T) {
	dto := &dtos.SearchTripResponseDTO{
		SearchTripResponsePayload: &pb.SearchTripResponsePayload{
			Id:            "trip123",
			From:          &pb.Location{Lat: 1, Lon: 2},
			To:            &pb.Location{Lat: 3, Lon: 4},
			DepartureDate: timestamppb.New(time.Now()),
			ArrivalDate:   timestamppb.New(time.Now()),
			Vehicle:       &pb.Vehicle{},
		},
	}
	model := dto.ToModel()
	if model != nil {
		t.Error("Expected nil model when IntermediateStops is nil")
	}
}

func TestTripSearchResponseToModel_ValidPayload(t *testing.T) {
	model := mockModel()
	dto := &dtos.SearchTripResponseDTO{}
	dto.FromModel(model)
	result := dto.ToModel()
	if result == nil {
		t.Fatal("Expected non-nil model")
	}
	if result.Id != model.Id {
		t.Errorf("Expected Id %s, got %s", model.Id, result.Id)
	}
	if len(result.IntermediateStops) != 0 {
		t.Errorf("Expected 0 stops, got %d", len(result.IntermediateStops))
	}
	if result.Price != model.Price {
		t.Errorf("Expected Price %f, got %f", model.Price, result.Price)
	}
	if result.AvailableSeats != model.AvailableSeats {
		t.Errorf("Expected AvailableSeats %d, got %d", model.AvailableSeats, result.AvailableSeats)
	}
	if result.RemainingSeats != model.RemainingSeats {
		t.Errorf("Expected RemainingSeats %d, got %d", model.RemainingSeats, result.RemainingSeats)
	}
	sortedPayloadRules := slices.Clone(dto.SearchTripResponsePayload.Rules)
	slices.Sort(sortedPayloadRules)
	sortedModelRules := slices.Clone(model.Rules)
	slices.Sort(sortedModelRules)
	if !reflect.DeepEqual(sortedPayloadRules, sortedModelRules) {
		t.Errorf("Expected Rules %v, got %v", model.Rules, dto.SearchTripResponsePayload.Rules)
	}
	if result.CreatedAt != model.CreatedAt {
		t.Errorf("Expected CreatedAt %v, got %v", model.CreatedAt, result.CreatedAt)
	}
	if result.UpdatedAt != model.UpdatedAt {
		t.Errorf("Expected UpdatedAt %v, got %v", model.UpdatedAt, result.UpdatedAt)
	}
}

func TestTripSearchResponseValidate_MissingFromOrTo(t *testing.T) {
	dto := &dtos.SearchTripResponseDTO{
		SearchTripResponsePayload: &pb.SearchTripResponsePayload{
			From:          nil,
			To:            nil,
			DepartureDate: timestamppb.New(time.Now()),
			ArrivalDate:   timestamppb.New(time.Now()),
			Driver:        "driver123",
			Vehicle:       &pb.Vehicle{},
		},
	}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument error for missing From/To")
	}
}

func TestTripSearchResponseValidate_MissingDepartureOrArrivalDate(t *testing.T) {
	dto := &dtos.SearchTripResponseDTO{
		SearchTripResponsePayload: &pb.SearchTripResponsePayload{
			From:          &pb.Location{Lat: 1, Lon: 2},
			To:            &pb.Location{Lat: 3, Lon: 4},
			DepartureDate: nil,
			ArrivalDate:   nil,
			Driver:        "driver123",
			Vehicle:       &pb.Vehicle{},
		},
	}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument error for missing DepartureDate/ArrivalDate")
	}
}

func TestTripSearchResponseValidate_MissingDriver(t *testing.T) {
	dto := &dtos.SearchTripResponseDTO{
		SearchTripResponsePayload: &pb.SearchTripResponsePayload{
			From:          &pb.Location{Lat: 1, Lon: 2},
			To:            &pb.Location{Lat: 3, Lon: 4},
			DepartureDate: timestamppb.New(time.Now()),
			ArrivalDate:   timestamppb.New(time.Now()),
			Driver:        "",
			Vehicle:       &pb.Vehicle{},
		},
	}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument error for missing Driver")
	}
}

func TestTripSearchResponseValidate_ValidPayload(t *testing.T) {
	dto := &dtos.SearchTripResponseDTO{
		SearchTripResponsePayload: &pb.SearchTripResponsePayload{
			From:          &pb.Location{Lat: 1, Lon: 2},
			To:            &pb.Location{Lat: 3, Lon: 4},
			DepartureDate: timestamppb.New(time.Now()),
			ArrivalDate:   timestamppb.New(time.Now()),
			Driver:        "driver123",
			Vehicle:       &pb.Vehicle{},
		},
	}
	err := dto.Validate()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}
