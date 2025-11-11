package repository

import (
	"car-pooling-go/internal/models"
	"encoding/json"
	"time"
)

type TripDAO struct {
	Trip
}

func (dao *TripDAO) ToModel() models.Trip {

	price, err := dao.Price.MarshalJSON()
	if err != nil {
		price = []byte("0")
	}
	priceFloat := float32(0)
	if err := json.Unmarshal(price, &priceFloat); err != nil {
		priceFloat = 0
	}

	stops := make([]models.Stop, len(dao.IntermediateStops))
	for i, stop := range dao.IntermediateStops {
		// convert Unix timestamps to time.Time
		arrivalDateTime := time.Unix(int64(stop.ArrivalDateTime), 0)
		departureDate := time.Unix(int64(stop.DepartureDateTime), 0)

		stops[i] = models.Stop{
			Location: models.Location{
				Lat:         stop.Location.Lat,
				Lon:         stop.Location.Lon,
				DisplayName: stop.Location.DisplayName,
			},
			ArrivalDateTime: arrivalDateTime,
			ArrivalDelay:    stop.ArrivalDelay,
			DepartureDate:   departureDate,
			DepartureDelay:  stop.DepartureDelay,
			StopSequence:    stop.StopSequence,
		}
	}

	return models.Trip{
		Id: dao.ID,
		From: models.Location{
			Lat:         dao.FromLat,
			Lon:         dao.FromLon,
			DisplayName: dao.FromDisplayName,
		},
		To: models.Location{
			Lat:         dao.ToLat,
			Lon:         dao.ToLon,
			DisplayName: dao.ToDisplayName,
		},
		DepartureDate:     dao.DepartureDate.Time,
		ArrivalDate:       dao.ArrivalDate.Time,
		Status:            models.TripStatus(dao.Status),
		AvailableSeats:    dao.AvailableSeats,
		Price:             priceFloat,
		IntermediateStops: stops,
		Rules:             dao.Rules,
		Driver:            dao.DriverUsername,
		Tenant:            dao.Tenant,
		Vehicle: &models.Vehicle{
			Id: dao.VehicleID,
		},

		CreatedAt: dao.CreatedAt.Time,
		UpdatedAt: dao.UpdatedAt.Time,
	}
}
