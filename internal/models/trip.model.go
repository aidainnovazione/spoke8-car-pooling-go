package models

import (
	"time"
)

type TripStatus string

const (
	ONGOING   TripStatus = "ONGOING"
	SCHEDULED TripStatus = "SCHEDULED"
	CANCELLED TripStatus = "CANCELLED"
	COMPLETED TripStatus = "COMPLETED"
	UPDATED   TripStatus = "UPDATED"
)

type Trip struct {
	Id                string
	From              Location
	To                Location
	DepartureDate     time.Time
	ArrivalDate       time.Time
	Status            TripStatus
	Driver            string
	Tenant            string
	Vehicle           *Vehicle
	AvailableSeats    int32
	Price             float32
	IntermediateStops []Stop
	Rules             []string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type AddTripRequestModel struct {
	From              Location
	To                Location
	DepartureDate     time.Time
	ArrivalDate       time.Time
	Status            TripStatus
	Vehicle           string
	AvailableSeats    int32
	Price             float32
	IntermediateStops []Stop
	Rules             []string

	// jwt session username
	Driver string
}

type SearchTripRequestModel struct {
	FromLat         float64
	FromLon         float64
	FromDisplayName string
	ToLat           float64
	ToLon           float64
	ToDisplayName   string
	StartAt         time.Time
	Passengers      int32
}

type SearchTripResponseModel struct {
	Id                string
	From              Location
	To                Location
	DepartureDate     time.Time
	ArrivalDate       time.Time
	Status            TripStatus
	Vehicle           Vehicle
	AvailableSeats    int32
	RemainingSeats    int32
	Price             float32
	IntermediateStops []Stop
	Rules             []string

	// matched stop for search
	MatchedFromStop int32
	MatchedToStop   int32

	// jwt session username
	Driver string
	Tenant string

	// date trackers
	CreatedAt time.Time
	UpdatedAt time.Time
}

/*
Location represents a geographical location with its latitude, longitude, and description.
Encoded as JSONB
*/
type Location struct {
	Lat         float64 `json:"latitude"`
	Lon         float64 `json:"longitude"`
	DisplayName string  `json:"displayName"`
}

type Stop struct {
	Location Location `json:"location"`
	// arrival
	ArrivalDateTime time.Time `json:"arrival_date_time"`
	ArrivalDelay    int       `json:"arrival_delay"`

	// departure
	DepartureDate  time.Time `json:"departure_date"`
	DepartureDelay int       `json:"departure_delay"`

	// order
	StopSequence int `json:"stop_sequence"`
}
