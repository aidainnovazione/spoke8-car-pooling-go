package models

import (
	"time"
)

type VehicleType string

const (
	CAR VehicleType = "CAR"
	VAN VehicleType = "VAN"
	SUV VehicleType = "SUV"
)

type FuelType string

const (
	PETROL   FuelType = "PETROL"
	DIESEL   FuelType = "DIESEL"
	ELECTRIC FuelType = "ELECTRIC"
	HYBRID   FuelType = "HYBRID"
	LPG      FuelType = "LPG"
)

type Vehicle struct {
	Id           string
	Make         string
	Model        string
	Year         int32
	Color        string
	LicensePlate string
	Type         VehicleType
	Seats        int32
	FuelType     FuelType
	Ac           bool
	Photo        string
	Username     string
	Tenant       string

	CreatedAt time.Time
	UpdatedAt time.Time
}
