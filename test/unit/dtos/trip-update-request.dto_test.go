package dtos_test

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"reflect"
	"slices"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Helpers
func ptr(s string) *string          { return &s }
func ptrInt32(v int32) *int32       { return &v }
func ptrFloat32(v float32) *float32 { return &v }

func makeValidTripUpdateRequestModel() *models.Trip {
	return &models.Trip{
		Id:            "trip123",
		From:          models.Location{Lat: 45.0, Lon: 9.0},
		To:            models.Location{Lat: 46.0, Lon: 10.0},
		DepartureDate: time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC),
		ArrivalDate:   time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC),
		Status:        models.TripStatus("ONGOING"),
		IntermediateStops: []models.Stop{
			{
				ArrivalDateTime: time.Date(2024, 6, 1, 11, 0, 0, 0, time.UTC),
				ArrivalDelay:    5,
				DepartureDate:   time.Date(2024, 6, 1, 11, 10, 0, 0, time.UTC),
				DepartureDelay:  2,
				StopSequence:    1,
			},
		},
		Vehicle:        &models.Vehicle{Id: "vehicle123"},
		AvailableSeats: 3,
		Price:          10,
		Rules: []string{
			"IsSmokeAllowed",
			"IsPetAllowed",
		},
	}
}

func makeValidTripUpdateRequestPayload() *pb.UpdateTripRequest {
	vehicleId := "vehicle123"
	status := "ONGOING"
	availableSeats := int32(3)
	price := float32(10.0)

	return &pb.UpdateTripRequest{
		Id:            "trip123",
		From:          &pb.Location{Lat: 45.0, Lon: 9.0, DisplayName: "Start Point"},
		To:            &pb.Location{Lat: 46.0, Lon: 10.0, DisplayName: "End Point"},
		DepartureDate: timestamppb.New(time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)),
		ArrivalDate:   timestamppb.New(time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)),
		Status:        &status,
		IntermediateStops: []*pb.Stop{
			{
				Location:          &pb.Location{Lat: 45.0, Lon: 9.0, DisplayName: "Start Point"},
				ArrivalDateTime:   timestamppb.New(time.Date(2024, 6, 1, 11, 0, 0, 0, time.UTC)),
				ArrivalDelay:      5,
				DepartureDateTime: timestamppb.New(time.Date(2024, 6, 1, 11, 10, 0, 0, time.UTC)),
				DepartureDelay:    2,
				StopSequence:      1,
			},
			{
				Location:          &pb.Location{Lat: 46.0, Lon: 10.0, DisplayName: "End Point"},
				ArrivalDateTime:   timestamppb.New(time.Date(2024, 6, 1, 11, 0, 0, 0, time.UTC)),
				ArrivalDelay:      5,
				DepartureDateTime: timestamppb.New(time.Date(2024, 6, 1, 11, 10, 0, 0, time.UTC)),
				DepartureDelay:    2,
				StopSequence:      2,
			},
		},
		VehicleId:      &vehicleId,
		AvailableSeats: &availableSeats,
		Price:          &price,
		Rules: []string{
			"IsSmokeAllowed",
			"IsFFP2MaskRequired",
		},
	}
}

func TestToModelMergeNoRules(t *testing.T) {
	availableSeats := int32(4)
	dto := &dtos.UpdateTripRequestDTO{
		UpdateTripRequest: &pb.UpdateTripRequest{
			Id: "trip123",
			From: &pb.Location{
				Lat: 45.0,
				Lon: 9.0,
			},
			AvailableSeats: &availableSeats,
		},
	}
	trip := models.Trip{
		Id:             "trip123",
		From:           models.Location{Lat: 0, Lon: 0},
		To:             models.Location{Lat: 0, Lon: 0},
		AvailableSeats: 1,
		Price:          1,
	}
	model := dto.ToModel(trip)

	if model.Id != "trip123" {
		t.Error("Id mismatch, expected 'trip123', got", model.Id)
	}
	if model.From.Lat != 45.0 || model.From.Lon != 9.0 {
		t.Error("From location mismatch: expected (45.0, 9.0), got", model.From)
	}
	if model.AvailableSeats != 4 {
		t.Error("AvailableSeats mismatch: expected 4, got", model.AvailableSeats)
	}
	if model.Price != 1 {
		t.Error("Price mismatch: expected 1, got", model.Price)
	}
	if !reflect.DeepEqual(dto.UpdateTripRequest.Rules, model.Rules) {
		t.Errorf("Expected Rules %v, got %v", model.Rules, dto.UpdateTripRequest.Rules)
	}
}

func TestToModelMerge(t *testing.T) {
	availableSeats := int32(4)
	dto := &dtos.UpdateTripRequestDTO{
		UpdateTripRequest: &pb.UpdateTripRequest{
			Id: "trip123",
			From: &pb.Location{
				Lat: 45.0,
				Lon: 9.0,
			},
			AvailableSeats: &availableSeats,
			Rules: []string{
				"IsSmokeAllowed",
			},
		},
	}
	trip := models.Trip{
		Id:             "trip123",
		From:           models.Location{Lat: 0, Lon: 0},
		To:             models.Location{Lat: 0, Lon: 0},
		AvailableSeats: 1,
		Price:          1,
		Rules: []string{
			"IsSmokeAllowed",
		},
	}
	model := dto.ToModel(trip)

	if model.Id != "trip123" {
		t.Error("Id mismatch, expected 'trip123', got", model.Id)
	}
	if model.From.Lat != 45.0 || model.From.Lon != 9.0 {
		t.Error("From location mismatch: expected (45.0, 9.0), got", model.From)
	}
	if model.AvailableSeats != 4 {
		t.Error("AvailableSeats mismatch: expected 4, got", model.AvailableSeats)
	}
	if model.Price != 1 {
		t.Error("Price mismatch: expected 1, got", model.Price)
	}
	sortedPayloadRules := slices.Clone(dto.UpdateTripRequest.Rules)
	slices.Sort(sortedPayloadRules)
	sortedModelRules := slices.Clone(model.Rules)
	slices.Sort(sortedModelRules)
	if !reflect.DeepEqual(sortedPayloadRules, sortedModelRules) {
		t.Errorf("Expected Rules %v, got %v", model.Rules, dto.UpdateTripRequest.Rules)
	}
}

func TestTripUpdateValidate(t *testing.T) {
	tests := []struct {
		name    string
		payload *pb.UpdateTripRequest
		wantErr codes.Code
	}{
		{"all valid", makeValidTripUpdateRequestPayload(), codes.OK},
		{"missing payload", nil, codes.InvalidArgument},
		// {"missing From", func() *pb.UpdateTripRequest {
		// 	p := makeValidTripUpdateRequestPayload()
		// 	p.From = nil
		// 	return p
		// }(), codes.InvalidArgument},
		// {"missing To", func() *pb.UpdateTripRequest {
		// 	p := makeValidTripUpdateRequestPayload()
		// 	p.To = nil
		// 	return p
		// }(), codes.InvalidArgument},
		{"negative AvailableSeats", func() *pb.UpdateTripRequest {
			p := makeValidTripUpdateRequestPayload()
			p.AvailableSeats = ptrInt32(-1)
			return p
		}(), codes.InvalidArgument},
		{"negative Price", func() *pb.UpdateTripRequest {
			p := makeValidTripUpdateRequestPayload()
			p.Price = ptrFloat32(-1)
			return p
		}(), codes.InvalidArgument},
		{"missing Status", func() *pb.UpdateTripRequest {
			p := makeValidTripUpdateRequestPayload()
			empty := ""
			p.Status = &empty
			return p
		}(), codes.InvalidArgument},
		{"invalid Status", func() *pb.UpdateTripRequest {
			p := makeValidTripUpdateRequestPayload()
			invalid := "INVALID_STATUS"
			p.Status = &invalid
			return p
		}(), codes.InvalidArgument},
		{"too few stops", &pb.UpdateTripRequest{
			From: &pb.Location{Lat: 1, Lon: 2},
			To:   &pb.Location{Lat: 3, Lon: 4},
			IntermediateStops: []*pb.Stop{
				{Location: &pb.Location{Lat: 1, Lon: 2}, StopSequence: 1},
			},
			Status: ptr("ONGOING"),
		}, codes.InvalidArgument},
		{"first stop mismatch", &pb.UpdateTripRequest{
			From: &pb.Location{Lat: 1, Lon: 2},
			To:   &pb.Location{Lat: 3, Lon: 4},
			IntermediateStops: []*pb.Stop{
				{Location: &pb.Location{Lat: 9, Lon: 9}, StopSequence: 1},
				{Location: &pb.Location{Lat: 3, Lon: 4}, StopSequence: 2},
			},
			Status: ptr("ONGOING"),
		}, codes.InvalidArgument},
		{"last stop mismatch", &pb.UpdateTripRequest{
			From: &pb.Location{Lat: 1, Lon: 2},
			To:   &pb.Location{Lat: 3, Lon: 4},
			IntermediateStops: []*pb.Stop{
				{Location: &pb.Location{Lat: 1, Lon: 2}, StopSequence: 1},
				{Location: &pb.Location{Lat: 9, Lon: 9}, StopSequence: 2},
			},
			Status: ptr("ONGOING"),
		}, codes.InvalidArgument},
		{"duplicate stop sequence", &pb.UpdateTripRequest{
			From: &pb.Location{Lat: 1, Lon: 2},
			To:   &pb.Location{Lat: 3, Lon: 4},
			IntermediateStops: []*pb.Stop{
				{Location: &pb.Location{Lat: 1, Lon: 2}, StopSequence: 1},
				{Location: &pb.Location{Lat: 3, Lon: 4}, StopSequence: 1},
			},
			Status: ptr("ONGOING"),
		}, codes.InvalidArgument},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := &dtos.UpdateTripRequestDTO{UpdateTripRequest: tt.payload}
			err := dto.Validate()
			if tt.wantErr == codes.OK {
				if err != nil {
					t.Errorf("expected no error, got %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("expected error, got nil")
				} else {
					st, _ := status.FromError(err)
					if st.Code() != tt.wantErr {
						t.Errorf("expected error code %v, got %v", tt.wantErr, st.Code())
					}
				}
			}
		})
	}
}
