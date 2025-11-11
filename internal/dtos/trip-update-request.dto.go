package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"fmt"
	"slices"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UpdateTripRequestDTO struct {
	*pb.UpdateTripRequest
}

func (t *UpdateTripRequestDTO) ToModel(model models.Trip) *models.Trip {
	if t.UpdateTripRequest == nil {
		return nil
	}

	tripToUpdate := model
	if t.UpdateTripRequest.From != nil {
		tripToUpdate.From = models.Location{
			Lat:         t.UpdateTripRequest.From.Lat,
			Lon:         t.UpdateTripRequest.From.Lon,
			DisplayName: t.UpdateTripRequest.From.DisplayName,
		}
	}
	if t.UpdateTripRequest.To != nil {
		tripToUpdate.To = models.Location{
			Lat:         t.UpdateTripRequest.To.Lat,
			Lon:         t.UpdateTripRequest.To.Lon,
			DisplayName: t.UpdateTripRequest.To.DisplayName,
		}
	}
	if t.UpdateTripRequest.DepartureDate != nil {
		tripToUpdate.DepartureDate = t.UpdateTripRequest.DepartureDate.AsTime()
	}
	if t.UpdateTripRequest.ArrivalDate != nil {
		tripToUpdate.ArrivalDate = t.UpdateTripRequest.ArrivalDate.AsTime()
	}
	if t.UpdateTripRequest.Status != nil {
		tripToUpdate.Status = models.TripStatus(*t.UpdateTripRequest.Status)
	}

	// convert stops to models
	stopModels := make([]models.Stop, len(t.UpdateTripRequest.IntermediateStops))
	for i, stop := range t.UpdateTripRequest.IntermediateStops {
		var arrivalDateTime time.Time
		if stop.ArrivalDateTime != nil {
			arrivalDateTime = stop.ArrivalDateTime.AsTime()
		}
		var departureDateTime time.Time
		if stop.DepartureDateTime != nil {
			departureDateTime = stop.DepartureDateTime.AsTime()
		}

		stopModels[i] = models.Stop{
			Location: models.Location{
				Lat:         stop.Location.Lat,
				Lon:         stop.Location.Lon,
				DisplayName: stop.Location.DisplayName,
			},
			ArrivalDateTime: arrivalDateTime,
			ArrivalDelay:    int(stop.ArrivalDelay),
			DepartureDate:   departureDateTime,
			DepartureDelay:  int(stop.DepartureDelay),
			StopSequence:    i + 1,
		}
	}

	if t.UpdateTripRequest.IntermediateStops != nil {
		tripToUpdate.IntermediateStops = t.addModelBoundaryStops(stopModels, tripToUpdate.From, tripToUpdate.To, tripToUpdate.DepartureDate, tripToUpdate.ArrivalDate)
	}
	if t.UpdateTripRequest.VehicleId != nil {
		if t.UpdateTripRequest.VehicleId != nil {
			tripToUpdate.Vehicle = &models.Vehicle{Id: *t.UpdateTripRequest.VehicleId}
		}
	}
	if t.UpdateTripRequest.AvailableSeats != nil {
		tripToUpdate.AvailableSeats = *t.UpdateTripRequest.AvailableSeats
	}
	if t.UpdateTripRequest.Price != nil {
		tripToUpdate.Price = *t.UpdateTripRequest.Price
	}
	if t.UpdateTripRequest.Rules != nil {
		tripToUpdate.Rules = t.UpdateTripRequest.Rules
	}
	// return update trip request model
	return &tripToUpdate
}

func (t *UpdateTripRequestDTO) Validate() error {
	// check required fields
	if t.UpdateTripRequest == nil {
		return status.Error(codes.InvalidArgument, "missing UpdateTripRequest")
	}

	data := t.UpdateTripRequest

	if data.From != nil {
		if data.From.DisplayName == "" {
			return status.Error(codes.InvalidArgument, "missing From.DisplayName")
		}
	}

	if data.To != nil {
		if data.To.DisplayName == "" {
			return status.Error(codes.InvalidArgument, "missing To.DisplayName")
		}
	}

	// check field values
	if data.Status != nil {
		tripStatus := data.Status
		if tripStatus != nil {
			allowedStatuses := []string{"ONGOING", "SCHEDULED", "CANCELLED", "COMPLETED", "UPDATED"}
			if !slices.Contains(allowedStatuses, *tripStatus) {
				return status.Error(codes.InvalidArgument, fmt.Sprintf("invalid trip status: '%s', (accepted: %v)", *tripStatus, allowedStatuses))
			}
		}
	}

	// if data.IntermediateStops != nil {

	// 	// check for duplicates in intermediate stops that have same sequence
	// 	stopSequences := make(map[int32]struct{})
	// 	for _, stop := range data.IntermediateStops {
	// 		stopSeq := stop.StopSequence
	// 		if _, exists := stopSequences[stopSeq]; exists {
	// 			return status.Error(codes.InvalidArgument, fmt.Sprintf("duplicate stop sequence found: %d", stopSeq))
	// 		}
	// 		stopSequences[stopSeq] = struct{}{}
	// 	}
	// }

	if data.Price != nil {
		if *data.Price < 0 {
			return status.Error(codes.InvalidArgument, "price must be positive")
		}
	}

	if data.AvailableSeats != nil {
		if *data.AvailableSeats < 0 {
			return status.Error(codes.InvalidArgument, "available seats must be positive")
		}
	}

	return nil
}

func (t *UpdateTripRequestDTO) addModelBoundaryStops(stops []models.Stop, from models.Location, to models.Location, departureDate time.Time, arrivalDate time.Time) []models.Stop {

	// add as first intermediate stop a predefined stop related to departure date and from location
	firstStop := models.Stop{
		Location: models.Location{
			Lat:         from.Lat,
			Lon:         from.Lon,
			DisplayName: from.DisplayName,
		},
		ArrivalDateTime: departureDate,
		ArrivalDelay:    0,
		DepartureDate:   departureDate,
		DepartureDelay:  0,
		StopSequence:    1,
	}

	// Prepend firstStop and update stop sequences to be coherent
	newStops := append([]models.Stop{firstStop}, stops...)
	for i := range newStops {
		newStops[i].StopSequence = i + 1
	}

	// add as last intermediate stop a predefined stop related to arrival date and to location
	lastStop := models.Stop{
		Location: models.Location{
			Lat:         to.Lat,
			Lon:         to.Lon,
			DisplayName: to.DisplayName,
		},
		ArrivalDateTime: arrivalDate,
		ArrivalDelay:    0,
		DepartureDate:   arrivalDate,
		DepartureDelay:  0,
		StopSequence:    len(newStops) + 1,
	}
	newStops = append(newStops, lastStop)
	// update the original stops slice
	return newStops
}
