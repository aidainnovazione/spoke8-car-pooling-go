package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SearchTripRequestDTO struct {
	*pb.SearchTripRequest
}

func (t *SearchTripRequestDTO) FromModel(model *models.SearchTripRequestModel) {
	if model == nil {
		return
	}

	t.SearchTripRequest = &pb.SearchTripRequest{
		FromLat:         model.FromLat,
		FromLon:         model.FromLon,
		FromDisplayName: model.FromDisplayName,
		ToLat:           model.ToLat,
		ToLon:           model.ToLon,
		ToDisplayName:   model.ToDisplayName,
		StartAt:         model.StartAt.String(),
		Passengers:      model.Passengers,
	}

}

func (t *SearchTripRequestDTO) ToModel() *models.SearchTripRequestModel {
	if t.SearchTripRequest == nil {
		return nil
	}

	startAt, _ := time.Parse(time.RFC3339, t.SearchTripRequest.StartAt)
	return &models.SearchTripRequestModel{
		FromLat:    t.SearchTripRequest.FromLat,
		FromLon:    t.SearchTripRequest.FromLon,
		ToLat:      t.SearchTripRequest.ToLat,
		ToLon:      t.SearchTripRequest.ToLon,
		StartAt:    startAt,
		Passengers: t.SearchTripRequest.Passengers,
	}

}

func (t *SearchTripRequestDTO) Validate() error {
	// check required fields
	if t.SearchTripRequest == nil {
		return status.Error(codes.InvalidArgument, "SearchTripRequest body is missing or invalid")
	}
	if t.SearchTripRequest.FromLat == 0 || t.SearchTripRequest.FromLon == 0 {
		return status.Error(codes.InvalidArgument, "missing FromLat or FromLon")
	}
	if t.SearchTripRequest.FromDisplayName == "" {
		return status.Error(codes.InvalidArgument, "missing FromDisplayName")
	}
	if t.SearchTripRequest.ToDisplayName == "" {
		return status.Error(codes.InvalidArgument, "missing ToDisplayName")
	}
	if t.SearchTripRequest.ToLat == 0 || t.SearchTripRequest.ToLon == 0 {
		return status.Error(codes.InvalidArgument, "missing ToLat or ToLon")
	}
	if t.SearchTripRequest.StartAt == "" {
		return status.Error(codes.InvalidArgument, "missing StartAt")
	}
	if t.SearchTripRequest.Passengers == 0 {
		return status.Error(codes.InvalidArgument, "missing Passengers")
	}

	// check field values
	if t.SearchTripRequest.Passengers <= 0 {
		return status.Error(codes.InvalidArgument, "Passengers must be greater than 0")
	}
	_, err := time.Parse(time.RFC3339, t.SearchTripRequest.StartAt)
	if err != nil {
		return status.Error(codes.InvalidArgument, "Invalid StartAt format, must be RFC3339")
	}

	return nil
}
