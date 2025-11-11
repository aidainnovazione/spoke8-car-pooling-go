package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type TripDTO struct {
	*pb.Trip
}

func (t *TripDTO) FromModel(model *models.Trip) {
	if model == nil {
		return
	}

	// convert stops to protobuf format
	stopsDto := []*pb.Stop{}

	filteredStops := []models.Stop{}
	if len(model.IntermediateStops) >= 2 {
		filteredStops = model.IntermediateStops[1 : len(model.IntermediateStops)-1]
	} else {
		filteredStops = model.IntermediateStops
	}
	for i, stop := range filteredStops {
		// parse stop.ArrivalDateTime (string) to time.Time

		stopsDto = append(stopsDto, &pb.Stop{
			Location: &pb.Location{
				Lat:         stop.Location.Lat,
				Lon:         stop.Location.Lon,
				DisplayName: stop.Location.DisplayName,
			},
			ArrivalDateTime:   timestamppb.New(stop.ArrivalDateTime),
			ArrivalDelay:      int32(stop.ArrivalDelay),
			DepartureDateTime: timestamppb.New(stop.DepartureDate),
			DepartureDelay:    int32(stop.DepartureDelay),
			StopSequence:      int32(i + 1),
		})
	}

	// create trip dto
	t.Trip = &pb.Trip{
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
		IntermediateStops: stopsDto,
		Driver:            model.Driver,
		AvailableSeats:    model.AvailableSeats,
		Price:             model.Price,
		Rules:             model.Rules,

		CreatedAt: timestamppb.New(model.CreatedAt),
		UpdatedAt: timestamppb.New(model.UpdatedAt),
	}

	if model.Vehicle != nil {
		vehicleDto := VehicleDTO{}
		vehicleDto.FromModel(model.Vehicle)
		t.Trip.Vehicle = vehicleDto.Vehicle
	} else {
		t.Trip.Vehicle = nil
	}
}

func (t *TripDTO) ToModel() *models.Trip {
	if t.Trip == nil {
		return nil
	}

	if t.Trip.From == nil || t.Trip.To == nil {
		return nil
	}

	stops := make([]models.Stop, len(t.Trip.IntermediateStops))
	for i, stop := range t.Trip.IntermediateStops {

		// parse stop.ArrivalDateTime (string) to time.Time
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

	var vehicle *models.Vehicle
	if t.Trip.Vehicle != nil {
		vehicle = &models.Vehicle{
			Id:           t.Trip.Vehicle.Id,
			Make:         t.Trip.Vehicle.Make,
			Model:        t.Trip.Vehicle.Model,
			LicensePlate: t.Trip.Vehicle.LicensePlate,
			Color:        t.Trip.Vehicle.Color,
			Seats:        t.Trip.Vehicle.Seats,
			Year:         t.Trip.Vehicle.Year,
			Type:         models.VehicleType(t.Trip.Vehicle.Type),
			FuelType:     models.FuelType(t.Trip.Vehicle.FuelType),
			Photo:        t.Trip.Vehicle.Photo,
			UpdatedAt:    t.Trip.Vehicle.UpdatedAt.AsTime(),
			CreatedAt:    t.Trip.Vehicle.CreatedAt.AsTime(),
		}
	} else {
		vehicle = nil
	}

	return &models.Trip{
		Id:                t.Trip.Id,
		From:              models.Location{Lat: t.Trip.From.Lat, Lon: t.Trip.From.Lon, DisplayName: t.Trip.From.DisplayName},
		To:                models.Location{Lat: t.Trip.To.Lat, Lon: t.Trip.To.Lon, DisplayName: t.Trip.To.DisplayName},
		Driver:            t.Trip.Driver,
		DepartureDate:     t.Trip.DepartureDate.AsTime(),
		ArrivalDate:       t.Trip.ArrivalDate.AsTime(),
		Status:            models.TripStatus(t.Trip.Status),
		IntermediateStops: stops,
		AvailableSeats:    t.Trip.AvailableSeats,
		Price:             t.Trip.Price,
		Rules:             t.Trip.Rules,
		Vehicle:           vehicle,

		CreatedAt: t.Trip.CreatedAt.AsTime(),
		UpdatedAt: t.Trip.UpdatedAt.AsTime(),
	}
}

func (t *TripDTO) Validate() error {
	if t.Trip.From == nil || t.Trip.To == nil {
		return fmt.Errorf("missing From or To attributes")
	}
	if t.Trip.From.DisplayName == "" {
		return fmt.Errorf("missing From.DisplayName")
	}
	if t.Trip.To.DisplayName == "" {
		return fmt.Errorf("missing To.DisplayName")
	}
	if t.Trip.DepartureDate == nil || t.Trip.ArrivalDate == nil {
		return fmt.Errorf("missing DepartureDate or ArrivalDate")
	}
	if t.Trip.Driver == "" {
		return fmt.Errorf("missing DriverId")
	}
	if t.Trip.IntermediateStops == nil {
		return fmt.Errorf("missing IntermediateStops")
	}

	return nil
}
