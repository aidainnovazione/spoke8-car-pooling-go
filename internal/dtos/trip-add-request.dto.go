package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"fmt"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AddTripRequestDTO struct {
	*pb.AddTripRequest
}

func (t *AddTripRequestDTO) ToModel() *models.AddTripRequestModel {
	if t.AddTripRequest == nil {
		return nil
	}

	// convert stops to models
	stopModels := make([]models.Stop, len(t.AddTripRequest.IntermediateStops))
	for i, stop := range t.AddTripRequest.IntermediateStops {
		var arrivalDateTime time.Time
		if stop.ArrivalDateTime != nil {
			arrivalDateTime = stop.ArrivalDateTime.AsTime()
		} else {
			arrivalDateTime = time.Time{}
		}
		var departureDateTime time.Time
		if stop.DepartureDateTime != nil {
			departureDateTime = stop.DepartureDateTime.AsTime()
		} else {
			departureDateTime = time.Time{}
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
			StopSequence:    int(stop.StopSequence),
		}
	}

	from := models.Location{
		Lat:         t.AddTripRequest.From.Lat,
		Lon:         t.AddTripRequest.From.Lon,
		DisplayName: t.AddTripRequest.From.DisplayName,
	}
	departureDate := t.AddTripRequest.DepartureDate.AsTime()
	to := models.Location{
		Lat:         t.AddTripRequest.To.Lat,
		Lon:         t.AddTripRequest.To.Lon,
		DisplayName: t.AddTripRequest.To.DisplayName,
	}
	arrivalDate := t.AddTripRequest.ArrivalDate.AsTime()
	stopModels = t.addModelBoundaryStops(stopModels, from, to, departureDate, arrivalDate)

	test := t.AddTripRequest.DepartureDate.AsTime()
	fmt.Println(test)

	return &models.AddTripRequestModel{
		From:              from,
		To:                to,
		DepartureDate:     departureDate,
		ArrivalDate:       arrivalDate,
		IntermediateStops: stopModels,
		Vehicle:           t.AddTripRequest.VehicleId,
		AvailableSeats:    t.AddTripRequest.AvailableSeats,
		Price:             t.AddTripRequest.Price,
		Rules:             t.AddTripRequest.Rules,
	}
}

func (t *AddTripRequestDTO) Validate() error {
	// check required fields
	if t.AddTripRequest == nil {
		return status.Error(codes.InvalidArgument, "missing AddTripRequest")
	}
	if t.AddTripRequest.From == nil || t.AddTripRequest.To == nil {
		return status.Error(codes.InvalidArgument, "missing From or To attributes")
	}
	if t.AddTripRequest.From.DisplayName == "" {
		return status.Error(codes.InvalidArgument, "missing From.DisplayName")
	}
	if t.AddTripRequest.To.DisplayName == "" {
		return status.Error(codes.InvalidArgument, "missing To.DisplayName")
	}
	if t.AddTripRequest.DepartureDate == nil {
		return status.Error(codes.InvalidArgument, "missing DepartureDate")
	}
	if t.AddTripRequest.VehicleId == "" {
		return status.Error(codes.InvalidArgument, "missing VehicleId")
	}
	if t.AddTripRequest.AvailableSeats < 0 {
		return status.Error(codes.InvalidArgument, "AvailableSeats cannot be negative")
	}
	if t.AddTripRequest.Price < 0 {
		return status.Error(codes.InvalidArgument, "Price cannot be negative")
	}

	// check departureDate is in the future
	if t.AddTripRequest.DepartureDate != nil && t.AddTripRequest.DepartureDate.AsTime().Before(time.Now()) {
		fmt.Println(t.AddTripRequest.DepartureDate.AsTime(), time.Now())
		return status.Error(codes.InvalidArgument, "DepartureDate must be in the future")
	}

	// check if arrivalDate is after departureDate
	if t.AddTripRequest.ArrivalDate != nil && t.AddTripRequest.ArrivalDate.AsTime().Before(t.AddTripRequest.DepartureDate.AsTime()) {
		return status.Error(codes.InvalidArgument, "ArrivalDate must be after DepartureDate")
	}

	// check arrivalDate is in the future
	if t.AddTripRequest.ArrivalDate != nil && t.AddTripRequest.ArrivalDate.AsTime().Before(time.Now()) {
		return status.Error(codes.InvalidArgument, "ArrivalDate must be in the future")
	}

	// check for duplicates in intermediate stops that have same sequence
	stopSequences := make(map[int32]struct{})
	for _, stop := range t.AddTripRequest.IntermediateStops {
		stopSeq := stop.StopSequence
		if _, exists := stopSequences[stopSeq]; exists {
			return status.Error(codes.InvalidArgument, fmt.Sprintf("duplicate stop sequence found: %d", stopSeq))
		}
		stopSequences[stopSeq] = struct{}{}
	}

	return nil
}

func (t *AddTripRequestDTO) addModelBoundaryStops(stops []models.Stop, from models.Location, to models.Location, departureDate time.Time, arrivalDate time.Time) []models.Stop {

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
