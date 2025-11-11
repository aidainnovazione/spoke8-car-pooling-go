package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type SearchTripResponseDTO struct {
	*pb.SearchTripResponsePayload
}

func (t *SearchTripResponseDTO) FromModel(model *models.SearchTripResponseModel) {
	if model == nil {
		return
	}

	// convert stops to protobuf format
	// Remove first and last stops
	var filteredStops []models.Stop
	if len(model.IntermediateStops) > 2 {
		filteredStops = model.IntermediateStops[1 : len(model.IntermediateStops)-1]
	} else {
		filteredStops = []models.Stop{}
	}
	stopsBuf := make([]*pb.Stop, len(filteredStops))
	for i, stop := range filteredStops {
		stopsBuf[i] = &pb.Stop{
			Location: &pb.Location{
				Lat:         stop.Location.Lat,
				Lon:         stop.Location.Lon,
				DisplayName: stop.Location.DisplayName,
			},
			ArrivalDateTime:   timestamppb.New(stop.ArrivalDateTime),
			ArrivalDelay:      int32(stop.ArrivalDelay),
			DepartureDateTime: timestamppb.New(stop.DepartureDate),
			DepartureDelay:    int32(stop.DepartureDelay),
			StopSequence:      int32(stop.StopSequence),
		}
	}

	// create trip dto
	t.SearchTripResponsePayload = &pb.SearchTripResponsePayload{
		Id: model.Id,
		From: &pb.Location{
			Lat:         model.From.Lat,
			Lon:         model.From.Lon,
			DisplayName: model.From.DisplayName,
		},
		To: &pb.Location{
			Lat:         model.To.Lat,
			Lon:         model.To.Lon,
			DisplayName: model.To.DisplayName,
		},
		DepartureDate:     timestamppb.New(model.DepartureDate),
		ArrivalDate:       timestamppb.New(model.ArrivalDate),
		Status:            fmt.Sprintf("%v", model.Status),
		IntermediateStops: stopsBuf,
		MatchedFromStop:   model.MatchedFromStop,
		MatchedToStop:     model.MatchedToStop,
		Driver:            model.Driver,
		Vehicle: &pb.Vehicle{
			Id:           model.Vehicle.Id,
			Make:         model.Vehicle.Make,
			Model:        model.Vehicle.Model,
			Year:         model.Vehicle.Year,
			Color:        model.Vehicle.Color,
			LicensePlate: model.Vehicle.LicensePlate,
			Type:         fmt.Sprintf("%s", model.Vehicle.Type),
			Seats:        model.Vehicle.Seats,
			FuelType:     fmt.Sprintf("%s", model.Vehicle.FuelType),
			Ac:           model.Vehicle.Ac,
			Photo:        model.Vehicle.Photo,
			UpdatedAt:    timestamppb.New(model.Vehicle.UpdatedAt),
			CreatedAt:    timestamppb.New(model.Vehicle.CreatedAt),
		},
		Price:          model.Price,
		AvailableSeats: model.AvailableSeats,
		RemainingSeats: model.RemainingSeats,
		Rules:          model.Rules,

		CreatedAt: timestamppb.New(model.CreatedAt),
		UpdatedAt: timestamppb.New(model.UpdatedAt),
	}
}

func (t *SearchTripResponseDTO) ToModel() *models.SearchTripResponseModel {
	if t.SearchTripResponsePayload == nil {
		return nil
	}

	if t.SearchTripResponsePayload.IntermediateStops == nil {
		return nil
	}
	stops := make([]models.Stop, len(t.SearchTripResponsePayload.IntermediateStops))
	for i, stop := range t.SearchTripResponsePayload.IntermediateStops {

		// convert stop.ArrivalDateTime (*timestamppb.Timestamp) to time.Time
		var arrivalDateTime time.Time
		if stop.ArrivalDateTime != nil {
			arrivalDateTime = stop.ArrivalDateTime.AsTime()
		} else {
			arrivalDateTime = time.Time{}
		}
		// convert stop.DepartureDateTime (*timestamppb.Timestamp) to time.Time
		var departureDateTime time.Time
		if stop.DepartureDateTime != nil {
			departureDateTime = stop.DepartureDateTime.AsTime()
		} else {
			departureDateTime = time.Time{}
		}

		stops[i] = models.Stop{
			Location: models.Location{
				Lat:         stop.Location.Lat,
				Lon:         stop.Location.Lon,
				DisplayName: stop.Location.DisplayName,
			},
			ArrivalDateTime: arrivalDateTime,
			ArrivalDelay:    int(stop.ArrivalDelay),
			DepartureDate:   departureDateTime,
			DepartureDelay:  int(stop.DepartureDelay),
			StopSequence:    int(stop.StopSequence),
		}
	}

	return &models.SearchTripResponseModel{
		Id: t.SearchTripResponsePayload.Id,
		From: models.Location{
			Lat:         t.SearchTripResponsePayload.From.Lat,
			Lon:         t.SearchTripResponsePayload.From.Lon,
			DisplayName: t.SearchTripResponsePayload.From.DisplayName,
		},
		To: models.Location{
			Lat:         t.SearchTripResponsePayload.To.Lat,
			Lon:         t.SearchTripResponsePayload.To.Lon,
			DisplayName: t.SearchTripResponsePayload.To.DisplayName,
		},
		DepartureDate:     t.SearchTripResponsePayload.DepartureDate.AsTime(),
		ArrivalDate:       t.SearchTripResponsePayload.ArrivalDate.AsTime(),
		Status:            models.TripStatus(t.SearchTripResponsePayload.Status),
		IntermediateStops: stops,
		MatchedFromStop:   t.SearchTripResponsePayload.MatchedFromStop,
		MatchedToStop:     t.SearchTripResponsePayload.MatchedToStop,
		AvailableSeats:    t.SearchTripResponsePayload.AvailableSeats,
		RemainingSeats:    t.SearchTripResponsePayload.RemainingSeats,
		Price:             t.SearchTripResponsePayload.Price,
		Rules:             t.SearchTripResponsePayload.Rules,
		Driver:            t.SearchTripResponsePayload.Driver,
		Vehicle: models.Vehicle{
			Id:           t.SearchTripResponsePayload.Vehicle.Id,
			Make:         t.SearchTripResponsePayload.Vehicle.Make,
			Model:        t.SearchTripResponsePayload.Vehicle.Model,
			Year:         t.SearchTripResponsePayload.Vehicle.Year,
			Color:        t.SearchTripResponsePayload.Vehicle.Color,
			LicensePlate: t.SearchTripResponsePayload.Vehicle.LicensePlate,
			Type:         models.VehicleType(t.SearchTripResponsePayload.Vehicle.Type),
			Seats:        t.SearchTripResponsePayload.Vehicle.Seats,
			FuelType:     models.FuelType(t.SearchTripResponsePayload.Vehicle.FuelType),
			Ac:           t.SearchTripResponsePayload.Vehicle.Ac,
			Photo:        t.SearchTripResponsePayload.Vehicle.Photo,
			UpdatedAt:    t.SearchTripResponsePayload.Vehicle.UpdatedAt.AsTime(),
			CreatedAt:    t.SearchTripResponsePayload.Vehicle.CreatedAt.AsTime(),
		},

		CreatedAt: t.SearchTripResponsePayload.CreatedAt.AsTime(),
		UpdatedAt: t.SearchTripResponsePayload.UpdatedAt.AsTime(),
	}
}

func getBoolValue(b *bool) bool {
	if b != nil {
		return *b
	}
	return false
}

func (t *SearchTripResponseDTO) Validate() error {
	if t.SearchTripResponsePayload.From == nil || t.SearchTripResponsePayload.To == nil {
		return status.Error(codes.InvalidArgument, "missing From or To attributes")
	}
	if t.SearchTripResponsePayload.DepartureDate == nil || t.SearchTripResponsePayload.ArrivalDate == nil {
		return status.Error(codes.InvalidArgument, "missing DepartureDate or ArrivalDate")
	}
	if t.SearchTripResponsePayload.Driver == "" {
		return status.Error(codes.InvalidArgument, "missing DriverId")
	}

	return nil
}
