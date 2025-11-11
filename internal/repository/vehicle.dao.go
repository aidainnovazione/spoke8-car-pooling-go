package repository

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/utils"
)

type VehicleDAO struct {
	Single   Vehicle
	Multiple []Vehicle
}

func (dao *VehicleDAO) ToModel() models.Vehicle {
	vehicle := dao.Single

	return dao.toModelRoutine(vehicle)
}

func (dao *VehicleDAO) ToModels() []models.Vehicle {
	var vehicles []models.Vehicle
	for _, vehicle := range dao.Multiple {
		vehicles = append(vehicles, dao.toModelRoutine(vehicle))
	}
	return vehicles
}

func (dao *VehicleDAO) toModelRoutine(vehicle Vehicle) models.Vehicle {
	photo := string(vehicle.Photo)
	// encode photo to base64
	if len(photo) > 0 {
		photo = utils.EncodeBase64(photo)
	}

	return models.Vehicle{
		Id:           vehicle.ID,
		Make:         vehicle.Make,
		Model:        vehicle.Model,
		Year:         vehicle.Year,
		Color:        vehicle.Color,
		LicensePlate: vehicle.LicensePlate,
		Type:         models.VehicleType(vehicle.Type),
		Seats:        vehicle.Seats,
		FuelType:     models.FuelType(vehicle.FuelType),
		Ac:           vehicle.Ac,
		Photo:        photo,
		Username:     vehicle.Username,
		Tenant:       vehicle.Tenant,

		CreatedAt: vehicle.CreatedAt.Time,
		UpdatedAt: vehicle.UpdatedAt.Time,
	}
}
