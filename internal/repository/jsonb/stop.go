package jsonb

type Stops []Stop

type Stop struct {
	// coords
	Location Location `json:"location"`

	// arrival
	ArrivalDateTime uint64 `json:"arrival_date_time"`
	ArrivalDelay    int    `json:"arrival_delay"`

	// departure
	DepartureDateTime uint64 `json:"departure_date_time"`
	DepartureDelay    int    `json:"departure_delay"`

	// order
	StopSequence int `json:"stop_sequence"`
}

type Location struct {
	Lat         float64 `json:"latitude"`
	Lon         float64 `json:"longitude"`
	DisplayName string  `json:"display_name"`
}
