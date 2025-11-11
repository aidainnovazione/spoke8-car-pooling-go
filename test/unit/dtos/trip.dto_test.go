package dtos_test

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
)

// func TestTripDTO_FromModel_NilModel(t *testing.T) {
// 	dto := &dtos.TripDTO{}
// 	dto.FromModel(nil)
// 	if dto != nil {
// 		t.Errorf("expected Trip to be nil when model is nil, got %+v", dto)
// 	}
// }

func TestTripDTO_FromModel_FullModel(t *testing.T) {
	now := time.Now()
	stop := models.Stop{
		Location:        models.Location{Lat: 1.23, Lon: 4.56},
		ArrivalDateTime: now,
		ArrivalDelay:    5,
		DepartureDate:   now,
		DepartureDelay:  3,
		StopSequence:    2,
	}
	vehicle := &models.Vehicle{
		Id:           "veh-1",
		Make:         "Toyota",
		Model:        "Corolla",
		LicensePlate: "XYZ123",
		Color:        "Blue",
		Seats:        4,
		Year:         2020,
		Type:         models.VehicleType("SEDAN"),
		FuelType:     models.FuelType("PETROL"),
		Photo:        "photo-url",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	model := &models.Trip{
		Id:                "trip-1",
		From:              models.Location{Lat: 10.1, Lon: 20.2},
		To:                models.Location{Lat: 30.3, Lon: 40.4},
		DepartureDate:     now,
		ArrivalDate:       now,
		Status:            models.TripStatus("ACTIVE"),
		IntermediateStops: []models.Stop{stop},
		Driver:            "driver-1",
		AvailableSeats:    3,
		Price:             99.99,
		Rules: []string{
			"IsSmokeAllowed",
		},
		Vehicle:   vehicle,
		CreatedAt: now,
		UpdatedAt: now,
	}

	dto := &dtos.TripDTO{}
	dto.FromModel(model)

	if dto.Trip.Id != model.Id {
		t.Errorf("expected Id %s, got %s", model.Id, dto.Trip.Id)
	}
	if dto.Trip.From.Lat != model.From.Lat || dto.Trip.From.Lon != model.From.Lon {
		t.Errorf("expected From %+v, got %+v", model.From, dto.Trip.From)
	}
	if dto.Trip.To.Lat != model.To.Lat || dto.Trip.To.Lon != model.To.Lon {
		t.Errorf("expected To %+v, got %+v", model.To, dto.Trip.To)
	}
	if dto.Trip.Status != "ACTIVE" {
		t.Errorf("expected Status ACTIVE, got %s", dto.Trip.Status)
	}
	if len(dto.Trip.IntermediateStops) != 1 {
		t.Errorf("expected 1 IntermediateStop, got %d", len(dto.Trip.IntermediateStops))
	}
	if dto.Trip.Vehicle == nil {
		t.Errorf("expected Vehicle to be initialized")
	}
	if dto.Trip.Vehicle.Id != vehicle.Id {
		t.Errorf("expected Vehicle.Id %s, got %s", vehicle.Id, dto.Trip.Vehicle.Id)
	}
	if !dto.Trip.CreatedAt.AsTime().Equal(now) {
		t.Errorf("expected CreatedAt %v, got %v", now, dto.Trip.CreatedAt.AsTime())
	}
	if !dto.Trip.UpdatedAt.AsTime().Equal(now) {
		t.Errorf("expected UpdatedAt %v, got %v", now, dto.Trip.UpdatedAt.AsTime())
	}
}

func TestTripDTO_FromModel_NilVehicle(t *testing.T) {
	now := time.Now()
	model := &models.Trip{
		Id:                "trip-2",
		From:              models.Location{Lat: 1, Lon: 2},
		To:                models.Location{Lat: 3, Lon: 4},
		DepartureDate:     now,
		ArrivalDate:       now,
		Status:            models.TripStatus("ACTIVE"),
		IntermediateStops: nil,
		Driver:            "driver-2",
		AvailableSeats:    2,
		Price:             50,
		Rules: []string{
			"IsPetAllowed",
		},
		Vehicle:   nil,
		CreatedAt: now,
		UpdatedAt: now,
	}
	dto := &dtos.TripDTO{}
	dto.FromModel(model)
	if dto.Vehicle != nil {
		t.Errorf("expected Vehicle to be nil")
	}
}

func TestTripDTO_ToModel_NilTrip(t *testing.T) {
	dto := &dtos.TripDTO{}
	if dto.ToModel() != nil {
		t.Errorf("expected nil, got %+v", dto.ToModel())
	}
}

func TestTripDTO_ToModel_FullTrip(t *testing.T) {
	now := time.Now()
	dto := &dtos.TripDTO{
		Trip: &pb.Trip{
			Id:            "trip-3",
			From:          &pb.Location{Lat: 5.5, Lon: 6.6, DisplayName: "Start Point"},
			To:            &pb.Location{Lat: 7.7, Lon: 8.8, DisplayName: "End Point"},
			DepartureDate: timestamppb.New(now),
			ArrivalDate:   timestamppb.New(now),
			Status:        "ACTIVE",
			IntermediateStops: []*pb.Stop{
				{
					Location:          &pb.Location{Lat: 9.9, Lon: 10.1, DisplayName: "Stop Stop Point"},
					ArrivalDateTime:   timestamppb.New(now),
					ArrivalDelay:      10,
					DepartureDateTime: timestamppb.New(now),
					DepartureDelay:    5,
					StopSequence:      1,
				},
			},
			Driver:         "driver-3",
			AvailableSeats: 4,
			Price:          120.5,
			Rules: []string{
				"IsSmokeAllowed",
			},
			Vehicle: &pb.Vehicle{
				Id:           "veh-3",
				Make:         "Honda",
				Model:        "Civic",
				LicensePlate: "ABC987",
				Color:        "Red",
				Seats:        5,
				Year:         2019,
				Type:         "SEDAN",
				FuelType:     "DIESEL",
				Photo:        "photo-url-3",
				CreatedAt:    timestamppb.New(now),
				UpdatedAt:    timestamppb.New(now),
			},
			CreatedAt: timestamppb.New(now),
			UpdatedAt: timestamppb.New(now),
		},
	}
	model := dto.ToModel()
	if model == nil {
		t.Fatalf("expected model to be initialized")
	}
	if model.Id != dto.Id {
		t.Errorf("expected Id %s, got %s", dto.Id, model.Id)
	}
	if model.From.Lat != dto.From.Lat {
		t.Errorf("expected From.Lat %f, got %f", dto.From.Lat, model.From.Lat)
	}
	if model.From.Lon != dto.From.Lon {
		t.Errorf("expected From.Lon %f, got %f", dto.From.Lon, model.From.Lon)
	}
	if model.From.DisplayName != dto.From.DisplayName {
		t.Errorf("expected From.DisplayName %s, got %s", dto.From.DisplayName, model.From.DisplayName)
	}
	if model.To.Lat != dto.To.Lat {
		t.Errorf("expected To.Lat %f, got %f", dto.To.Lat, model.To.Lat)
	}
	if model.To.Lon != dto.To.Lon {
		t.Errorf("expected To.Lon %f, got %f", dto.To.Lon, model.To.Lon)
	}
	if model.To.DisplayName != dto.To.DisplayName {
		t.Errorf("expected To.DisplayName %s, got %s", dto.To.DisplayName, model.To.DisplayName)
	}
	if model.Vehicle == nil || model.Vehicle.Id != dto.Vehicle.Id {
		t.Errorf("expected Vehicle.Id %s, got %v", dto.Vehicle.Id, model.Vehicle)
	}
	if len(model.IntermediateStops) != 1 {
		t.Errorf("expected 1 IntermediateStop, got %d", len(model.IntermediateStops))
	}
	if !model.CreatedAt.Equal(now) {
		t.Errorf("expected CreatedAt %v, got %v", now, model.CreatedAt)
	}
	if !model.UpdatedAt.Equal(now) {
		t.Errorf("expected UpdatedAt %v, got %v", now, model.UpdatedAt)
	}
}

func TestTripDTO_Validate(t *testing.T) {
	now := time.Now()
	validTrip := &pb.Trip{
		From:              &pb.Location{Lat: 1, Lon: 2, DisplayName: "Start Point"},
		To:                &pb.Location{Lat: 3, Lon: 4, DisplayName: "End Point"},
		DepartureDate:     timestamppb.New(now),
		ArrivalDate:       timestamppb.New(now),
		Driver:            "driver-5",
		IntermediateStops: []*pb.Stop{},
	}
	dto := &dtos.TripDTO{Trip: validTrip}
	if err := dto.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	cases := []struct {
		name    string
		trip    *pb.Trip
		wantErr string
	}{
		{"missing From", &pb.Trip{To: &pb.Location{Lat: 1, Lon: 2, DisplayName: "Start Point"}, DepartureDate: timestamppb.New(now), ArrivalDate: timestamppb.New(now), Driver: "d", IntermediateStops: []*pb.Stop{}}, "missing From or To attributes"},
		{"missing To", &pb.Trip{From: &pb.Location{Lat: 1, Lon: 2, DisplayName: "Start Point"}, DepartureDate: timestamppb.New(now), ArrivalDate: timestamppb.New(now), Driver: "d", IntermediateStops: []*pb.Stop{}}, "missing From or To attributes"},
		{"missing DepartureDate", &pb.Trip{From: &pb.Location{Lat: 1, Lon: 2, DisplayName: "Start Point"}, To: &pb.Location{Lat: 3, Lon: 4, DisplayName: "End Point"}, ArrivalDate: timestamppb.New(now), Driver: "d", IntermediateStops: []*pb.Stop{}}, "missing DepartureDate or ArrivalDate"},
		{"missing ArrivalDate", &pb.Trip{From: &pb.Location{Lat: 1, Lon: 2, DisplayName: "Start Point"}, To: &pb.Location{Lat: 3, Lon: 4, DisplayName: "End Point"}, DepartureDate: timestamppb.New(now), Driver: "d", IntermediateStops: []*pb.Stop{}}, "missing DepartureDate or ArrivalDate"},
		{"missing Driver", &pb.Trip{From: &pb.Location{Lat: 1, Lon: 2, DisplayName: "Start Point"}, To: &pb.Location{Lat: 3, Lon: 4, DisplayName: "End Point"}, DepartureDate: timestamppb.New(now), ArrivalDate: timestamppb.New(now), IntermediateStops: []*pb.Stop{}}, "missing DriverId"},
		{"missing IntermediateStops", &pb.Trip{From: &pb.Location{Lat: 1, Lon: 2, DisplayName: "Start Point"}, To: &pb.Location{Lat: 3, Lon: 4, DisplayName: "End Point"}, DepartureDate: timestamppb.New(now), ArrivalDate: timestamppb.New(now), Driver: "d"}, "missing IntermediateStops"},
	}
	for _, tc := range cases {
		dto := &dtos.TripDTO{Trip: tc.trip}
		err := dto.Validate()
		if err == nil || err.Error() != tc.wantErr {
			t.Errorf("case %s: expected error %q, got %v", tc.name, tc.wantErr, err)
		}
	}
}
