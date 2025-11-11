package repository

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/utils"
	"encoding/json"
	"time"
)

type TripSearchDAO struct {
	Single   SearchTripsRow
	Multiple []SearchTripsRow
}

func (dao *TripSearchDAO) ToModel() models.SearchTripResponseModel {
	return dao.toModelRoutine(dao.Single)
}

func (dao *TripSearchDAO) ToModels() []models.SearchTripResponseModel {
	var models []models.SearchTripResponseModel
	for _, row := range dao.Multiple {
		models = append(models, dao.toModelRoutine(row))
	}
	return models
}

func (dao *TripSearchDAO) toModelRoutine(searchTripRow SearchTripsRow) models.SearchTripResponseModel {

	price, err := searchTripRow.Price.MarshalJSON()
	if err != nil {
		price = []byte("0")
	}
	priceFloat := float32(0)
	if err := json.Unmarshal(price, &priceFloat); err != nil {
		priceFloat = 0
	}

	var stops []models.Stop

	for _, stop := range searchTripRow.IntermediateStops {
		stopModel := models.Stop{
			Location: models.Location{
				Lat:         stop.Location.Lat,
				Lon:         stop.Location.Lon,
				DisplayName: stop.Location.DisplayName,
			},
			ArrivalDateTime: time.Unix(int64(stop.ArrivalDateTime), 0),
			ArrivalDelay:    int(stop.ArrivalDelay),
			DepartureDate:   time.Unix(int64(stop.DepartureDateTime), 0),
			DepartureDelay:  int(stop.DepartureDelay),
			StopSequence:    int(stop.StopSequence),
		}
		stops = append(stops, stopModel)
	}

	photo := utils.EncodeBase64(string(searchTripRow.Vehicle.Photo))

	return models.SearchTripResponseModel{
		Id: searchTripRow.ID,
		From: models.Location{
			// convert Unix timestamps to time.Time
			Lat:         searchTripRow.FromLat,
			Lon:         searchTripRow.FromLon,
			DisplayName: searchTripRow.FromDisplayName,
		},
		To: models.Location{
			Lat:         searchTripRow.ToLat,
			Lon:         searchTripRow.ToLon,
			DisplayName: searchTripRow.ToDisplayName,
		},
		DepartureDate:     searchTripRow.DepartureDate.Time,
		ArrivalDate:       searchTripRow.ArrivalDate.Time,
		Status:            models.TripStatus(searchTripRow.Status),
		AvailableSeats:    searchTripRow.AvailableSeats,
		RemainingSeats:    searchTripRow.RemainingSeats,
		Price:             priceFloat,
		IntermediateStops: stops,

		Vehicle: models.Vehicle{
			Id:           searchTripRow.Vehicle.ID,
			Make:         searchTripRow.Vehicle.Make,
			Model:        searchTripRow.Vehicle.Model,
			Year:         searchTripRow.Vehicle.Year,
			Color:        searchTripRow.Vehicle.Color,
			LicensePlate: searchTripRow.Vehicle.LicensePlate,
			Type:         models.VehicleType(searchTripRow.Vehicle.Type),
			Seats:        searchTripRow.Vehicle.Seats,
			FuelType:     models.FuelType(searchTripRow.Vehicle.FuelType),
			Ac:           searchTripRow.Vehicle.Ac,
			Photo:        photo,
			Username:     searchTripRow.Vehicle.Username,
			Tenant:       searchTripRow.Vehicle.Tenant,
			UpdatedAt:    searchTripRow.Vehicle.UpdatedAt.Time,
			CreatedAt:    searchTripRow.Vehicle.CreatedAt.Time,
		},

		// matched stops
		MatchedFromStop: searchTripRow.MatchedFromStop,
		MatchedToStop:   searchTripRow.MatchedToStop,

		Rules:  searchTripRow.Rules,
		Driver: searchTripRow.DriverUsername,
		Tenant: searchTripRow.Tenant,

		CreatedAt: searchTripRow.CreatedAt.Time,
		UpdatedAt: searchTripRow.UpdatedAt.Time,
	}
}
