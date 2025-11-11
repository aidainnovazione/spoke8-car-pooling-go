package dtos_test

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"testing"
)

func TestBookProcessRequestDTO_FromModel_NilModel(t *testing.T) {
	dto := &dtos.BookProcessRequestDTO{}
	dto.FromModel(nil)

	if dto.ProcessTripBookRequest != nil {
		t.Errorf("expected ProcessTripBookRequest to be nil when model is nil")
	}
}

func TestBookProcessRequestDTO_ToModel_FieldsPreserved(t *testing.T) {
	dto := &dtos.BookProcessRequestDTO{
		ProcessTripBookRequest: &pb.ProcessTripBookRequest{
			TripId:      "trip-abc",
			PassengerId: "passenger-def",
		},
	}
	model := dto.ToModel()
	if model.TripId != "trip-abc" || model.PassengerId != "passenger-def" {
		t.Errorf("fields not preserved: got %+v", model)
	}
}

func TestBookProcessRequestDTO_Validate_ErrorMessages(t *testing.T) {
	dto := &dtos.BookProcessRequestDTO{}
	err := dto.Validate()
	if err == nil || err.Error() != "rpc error: code = InvalidArgument desc = ProcessTripBookRequest body is missing or invalid" {
		t.Errorf("unexpected error: %v", err)
	}

	dto = &dtos.BookProcessRequestDTO{
		ProcessTripBookRequest: &pb.ProcessTripBookRequest{
			TripId:      "",
			PassengerId: "passenger-1",
		},
	}
	err = dto.Validate()
	if err == nil || err.Error() != "rpc error: code = InvalidArgument desc = missing TripId" {
		t.Errorf("unexpected error: %v", err)
	}

	dto = &dtos.BookProcessRequestDTO{
		ProcessTripBookRequest: &pb.ProcessTripBookRequest{
			TripId:      "trip-1",
			PassengerId: "",
		},
	}
	err = dto.Validate()
	if err == nil || err.Error() != "rpc error: code = InvalidArgument desc = missing PassengerId" {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestBookProcessRequestDTO_Validate_ValidRequest(t *testing.T) {
	dto := &dtos.BookProcessRequestDTO{
		ProcessTripBookRequest: &pb.ProcessTripBookRequest{
			TripId:      "trip-xyz",
			PassengerId: "passenger-xyz",
		},
	}
	err := dto.Validate()
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestBookProcessRequestDTO_FromModel_EmptyFields(t *testing.T) {
	model := &models.BookTripRequestModel{
		TripId:      "",
		PassengerId: "",
	}
	dto := &dtos.BookProcessRequestDTO{}
	dto.FromModel(model)
	if dto.ProcessTripBookRequest.TripId != "" || dto.ProcessTripBookRequest.PassengerId != "" {
		t.Errorf("expected empty fields, got %+v", dto.ProcessTripBookRequest)
	}
}

func TestBookProcessRequestDTO_FromModel_OverwriteExisting(t *testing.T) {
	dto := &dtos.BookProcessRequestDTO{
		ProcessTripBookRequest: &pb.ProcessTripBookRequest{
			TripId:      "old-trip",
			PassengerId: "old-passenger",
		},
	}
	model := &models.BookTripRequestModel{
		TripId:      "new-trip",
		PassengerId: "new-passenger",
	}
	dto.FromModel(model)
	if dto.ProcessTripBookRequest.TripId != "new-trip" || dto.ProcessTripBookRequest.PassengerId != "new-passenger" {
		t.Errorf("expected fields to be overwritten, got %+v", dto.ProcessTripBookRequest)
	}
}
