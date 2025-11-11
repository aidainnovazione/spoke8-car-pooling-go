package dtos_test

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestTripSearchRequestFromModel_NilModel(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{}
	dto.FromModel(nil)
	if dto.SearchTripRequest != nil {
		t.Error("Expected SearchTripRequest to be nil when model is nil")
	}
}

func TestTripSearchRequestFromModel_ValidModel(t *testing.T) {
	startAt := time.Now().UTC().Truncate(time.Second)
	model := &models.SearchTripRequestModel{
		FromLat:         1.1,
		FromLon:         2.2,
		FromDisplayName: "Start Point",
		ToLat:           3.3,
		ToLon:           4.4,
		ToDisplayName:   "End Point",
		StartAt:         startAt,
		Passengers:      2,
	}
	dto := &dtos.SearchTripRequestDTO{}
	dto.FromModel(model)
	payload := dto.SearchTripRequest
	if payload == nil {
		t.Fatal("Expected SearchTripRequest to be set")
	}
	if payload.FromLat != model.FromLat || payload.FromLon != model.FromLon ||
		payload.ToLat != model.ToLat || payload.ToLon != model.ToLon ||
		payload.Passengers != model.Passengers || payload.StartAt != startAt.String() ||
		payload.FromDisplayName != model.FromDisplayName || payload.ToDisplayName != model.ToDisplayName {
		t.Error("Payload fields do not match model fields")
	}
}

func TestTripSearchRequestToModel_NilPayload(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{}
	model := dto.ToModel()
	if model != nil {
		t.Error("Expected model to be nil when payload is nil")
	}
}

func TestTripSearchRequestToModel_ValidPayload(t *testing.T) {
	startAt := time.Now().UTC().Truncate(time.Second)
	payload := &pb.SearchTripRequest{
		FromLat:         1.1,
		FromLon:         2.2,
		FromDisplayName: "Start Point",
		ToLat:           3.3,
		ToLon:           4.4,
		ToDisplayName:   "End Point",
		StartAt:         startAt.Format(time.RFC3339),
		Passengers:      3,
	}
	dto := &dtos.SearchTripRequestDTO{SearchTripRequest: payload}
	model := dto.ToModel()
	if model == nil {
		t.Fatal("Expected model to be set")
	}
	if model.FromLat != payload.FromLat || model.FromLon != payload.FromLon ||
		model.ToLat != payload.ToLat || model.ToLon != payload.ToLon ||
		model.Passengers != payload.Passengers || !model.StartAt.Equal(startAt) {
		t.Error("Model fields do not match payload fields")
	}
}

func TestTripSearchRequestValidate_NilPayload(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument error for nil payload")
	}
}

func TestTripSearchRequestValidate_MissingFromLatOrFromLon(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{
		SearchTripRequest: &pb.SearchTripRequest{
			FromLat:         0,
			FromLon:         0,
			FromDisplayName: "Start Point",
			ToLat:           1,
			ToLon:           1,
			StartAt:         time.Now().Format(time.RFC3339),
			Passengers:      1,
		},
	}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument error for missing FromLat or FromLon")
	}
}

func TestTripSearchRequestValidate_MissingStartAt(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{
		SearchTripRequest: &pb.SearchTripRequest{
			FromLat:         1,
			FromLon:         1,
			FromDisplayName: "Start Point",
			ToLat:           2,
			ToLon:           2,
			ToDisplayName:   "End Point",
			StartAt:         "",
			Passengers:      1,
		},
	}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument error for missing StartAt")
	}
}

func TestTripSearchRequestValidate_MissingPassengers(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{
		SearchTripRequest: &pb.SearchTripRequest{
			FromLat:         1,
			FromLon:         1,
			FromDisplayName: "Start Point",
			ToLat:           2,
			ToLon:           2,
			ToDisplayName:   "End Point",
			StartAt:         time.Now().Format(time.RFC3339),
			Passengers:      0,
		},
	}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument error for missing Passengers")
	}
}

func TestTripSearchRequestValidate_PassengersLessThanOrEqualZero(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{
		SearchTripRequest: &pb.SearchTripRequest{
			FromLat:         1,
			FromLon:         1,
			FromDisplayName: "Start Point",
			ToLat:           2,
			ToLon:           2,
			ToDisplayName:   "End Point",
			StartAt:         time.Now().Format(time.RFC3339),
			Passengers:      -1,
		},
	}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument error for Passengers <= 0")
	}
}

func TestTripSearchRequestValidate_InvalidStartAtFormat(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{
		SearchTripRequest: &pb.SearchTripRequest{
			FromLat:         1,
			FromLon:         1,
			FromDisplayName: "Start Point",
			ToLat:           2,
			ToLon:           2,
			ToDisplayName:   "End Point",
			StartAt:         "invalid-date",
			Passengers:      1,
		},
	}
	err := dto.Validate()
	if err == nil || status.Code(err) != codes.InvalidArgument {
		t.Error("Expected InvalidArgument error for invalid StartAt format")
	}
}

func TestTripSearchRequestValidate_ValidPayload(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{
		SearchTripRequest: &pb.SearchTripRequest{
			FromLat:         1,
			FromLon:         1,
			FromDisplayName: "Start Point",
			ToLat:           2,
			ToLon:           2,
			ToDisplayName:   "End Point",
			StartAt:         time.Now().Format(time.RFC3339),
			Passengers:      1,
		},
	}
	err := dto.Validate()
	if err != nil {
		t.Errorf("Expected no error for valid payload, got: %v", err)
	}
}

func TestTripSearchRequestValidate_NoFromDisplayName(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{
		SearchTripRequest: &pb.SearchTripRequest{
			FromLat:       1,
			FromLon:       1,
			ToLat:         2,
			ToLon:         2,
			ToDisplayName: "End Point",
			StartAt:       time.Now().Format(time.RFC3339),
			Passengers:    1,
		},
	}
	err := dto.Validate()
	if err == nil {
		t.Errorf("expected error for missing FromDisplayName, got none")
	}
	if err.Error() != "rpc error: code = InvalidArgument desc = missing FromDisplayName" {
		t.Errorf("expected error 'rpc error: code = InvalidArgument desc = missing FromDisplayName' got: %v", err)
	}
}

func TestTripSearchRequestValidate_NoToDisplayName(t *testing.T) {
	dto := &dtos.SearchTripRequestDTO{
		SearchTripRequest: &pb.SearchTripRequest{
			FromLat:         1,
			FromLon:         1,
			FromDisplayName: "Start Point",
			ToLat:           2,
			ToLon:           2,
			StartAt:         time.Now().Format(time.RFC3339),
			Passengers:      1,
		},
	}
	err := dto.Validate()
	if err == nil {
		t.Errorf("expected error for missing ToDisplayName, got none")
	}
	if err.Error() != "rpc error: code = InvalidArgument desc = missing ToDisplayName" {
		t.Errorf("expected error 'rpc error: code = InvalidArgument desc = missing ToDisplayName' got: %v", err)
	}
}
