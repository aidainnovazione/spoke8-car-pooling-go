package repository

import (
	"car-pooling-go/internal/models"
)

type TripByTenantDAO struct {
	Single   GetTenantTripsWithVehicleRow
	Multiple []GetTenantTripsWithVehicleRow
}

func (dao *TripByTenantDAO) ToModel() models.Trip {
	return dao.toModelAux(dao.Single)
}

func (dao *TripByTenantDAO) ToModels() []models.Trip {
	trips := make([]models.Trip, len(dao.Multiple))
	for i, tripWithVehicle := range dao.Multiple {
		trips[i] = dao.toModelAux(tripWithVehicle)
	}
	return trips
}

func (dao *TripByTenantDAO) toModelAux(tripWithVehicle GetTenantTripsWithVehicleRow) models.Trip {
	// get trip and vehicle
	trip := tripWithVehicle.Trip
	vehicle := tripWithVehicle.Vehicle

	// get trip model
	tripDao := TripDAO{
		Trip: trip,
	}
	tripModel := tripDao.ToModel()

	// get vehicle model
	vehicleDao := VehicleDAO{
		Single: vehicle,
	}
	vehicleModel := vehicleDao.ToModel()

	// add vehicle model to trip model
	tripModel.Vehicle = &vehicleModel

	return tripModel
}
