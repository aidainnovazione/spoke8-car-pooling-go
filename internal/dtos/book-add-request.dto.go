package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BookAddRequestDTO struct {
	*pb.BookTripRequest
}

func (b *BookAddRequestDTO) FromModel(model *models.BookTripRequest) {
	// create book request dto
	b.BookTripRequest = &pb.BookTripRequest{
		TripId:      model.TripId,
		BookedSeats: int32(model.BookedSeats),
	}
}

func (b *BookAddRequestDTO) ToModel() models.BookTripRequest {
	if b.BookTripRequest == nil {
		return models.BookTripRequest{}
	}

	// create book request model
	return models.BookTripRequest{
		TripId:      b.BookTripRequest.TripId,
		BookedSeats: int(b.BookTripRequest.BookedSeats),
		StartIndex:  int(b.BookTripRequest.StartIndex),
		EndIndex:    int(b.BookTripRequest.EndIndex),
	}
}

func (b *BookAddRequestDTO) Validate() error {
	// check required fields
	if b.BookTripRequest == nil {
		return status.Error(codes.InvalidArgument, "BookTripRequest body is missing or invalid")
	}
	if b.BookTripRequest.TripId == "" {
		return status.Error(codes.InvalidArgument, "missing TripId")
	}

	// check field values
	if b.BookTripRequest.BookedSeats <= 0 {
		return status.Error(codes.InvalidArgument, "booked seats must be greater than 0")
	}
	if b.BookTripRequest.StartIndex < 0 {
		return status.Error(codes.InvalidArgument, "start index must be greater than or equal to 0")
	}
	if b.BookTripRequest.EndIndex < 0 {
		return status.Error(codes.InvalidArgument, "end index must be greater than or equal to 0")
	}

	return nil
}
