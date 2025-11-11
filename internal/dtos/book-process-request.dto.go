package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BookProcessRequestDTO struct {
	*pb.ProcessTripBookRequest
}

func (b *BookProcessRequestDTO) FromModel(model *models.BookTripRequestModel) {
	if model == nil {
		b.ProcessTripBookRequest = nil
		return
	}
	// create book request dto
	b.ProcessTripBookRequest = &pb.ProcessTripBookRequest{
		TripId:      model.TripId,
		PassengerId: model.PassengerId,
	}
}

func (b *BookProcessRequestDTO) ToModel() models.BookTripRequestModel {
	if b.ProcessTripBookRequest == nil {
		return models.BookTripRequestModel{}
	}

	// create book request model
	return models.BookTripRequestModel{
		TripId:      b.ProcessTripBookRequest.TripId,
		PassengerId: b.ProcessTripBookRequest.PassengerId,
		Status:      models.BookStatus(b.ProcessTripBookRequest.Status),
	}
}

func (b *BookProcessRequestDTO) Validate() error {
	// check required fields
	if b.ProcessTripBookRequest == nil {
		return status.Error(codes.InvalidArgument, "ProcessTripBookRequest body is missing or invalid")
	}
	if b.ProcessTripBookRequest.TripId == "" {
		return status.Error(codes.InvalidArgument, "missing TripId")
	}
	if b.ProcessTripBookRequest.PassengerId == "" {
		return status.Error(codes.InvalidArgument, "missing PassengerId")
	}

	return nil
}
