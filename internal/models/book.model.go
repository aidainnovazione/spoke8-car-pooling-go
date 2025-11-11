package models

import (
	"time"
)

type BookStatus string

const (
	PENDING  BookStatus = "PENDING"
	ACCEPTED BookStatus = "CONFIRMED"
	REJECTED BookStatus = "DENIED"
)

type BookWithRelations struct {
	Tenant    string
	Passenger string
	Trip      Trip

	Status      BookStatus
	BookedSeats int
	StartIndex  int
	EndIndex    int

	CreatedAt time.Time
	UpdatedAt time.Time
}

type Book struct {
	Tenant    string
	Passenger string
	TripId    string

	Status      BookStatus
	BookedSeats int
	StartIndex  int
	EndIndex    int

	CreatedAt time.Time
	UpdatedAt time.Time
}

type BookTripRequest struct {
	TripId      string
	BookedSeats int
	StartIndex  int
	EndIndex    int
}

type BookTripRequestModel struct {
	TripId      string
	Tenant      string
	PassengerId string
	Status      BookStatus
}
