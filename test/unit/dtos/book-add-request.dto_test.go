package dtos_test

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestFromModel(t *testing.T) {
	model := &models.BookTripRequest{
		TripId:      "trip-123",
		BookedSeats: 3,
	}

	dto := &dtos.BookAddRequestDTO{}
	dto.FromModel(model)

	if dto.BookTripRequest == nil {
		t.Fatalf("expected BookTripRequest to be initialized")
	}
	if dto.BookTripRequest.TripId != model.TripId {
		t.Errorf("expected TripId %s, got %s", model.TripId, dto.BookTripRequest.TripId)
	}
	if dto.BookTripRequest.BookedSeats != int32(model.BookedSeats) {
		t.Errorf("expected BookedSeats %d, got %d", model.BookedSeats, dto.BookTripRequest.BookedSeats)
	}

}

func TestToModel(t *testing.T) {

	t.Run("non-nil BookTripRequest", func(t *testing.T) {
		dto := &dtos.BookAddRequestDTO{
			BookTripRequest: &pb.BookTripRequest{
				TripId:      "trip-456",
				BookedSeats: 2,
			},
		}
		model := dto.ToModel()
		if model.TripId != "trip-456" {
			t.Errorf("expected TripId trip-456, got %s", model.TripId)
		}
		if model.BookedSeats != 2 {
			t.Errorf("expected BookedSeats 2, got %d", model.BookedSeats)
		}
	})
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		dto     *dtos.BookAddRequestDTO
		wantErr codes.Code
	}{
		{
			name:    "nil request",
			dto:     &dtos.BookAddRequestDTO{},
			wantErr: codes.InvalidArgument,
		},
		{
			name: "missing TripId",
			dto: &dtos.BookAddRequestDTO{
				BookTripRequest: &pb.BookTripRequest{
					TripId:      "",
					BookedSeats: 2,
				},
			},
			wantErr: codes.InvalidArgument,
		},
		{
			name: "missing BookedSeats",
			dto: &dtos.BookAddRequestDTO{
				BookTripRequest: &pb.BookTripRequest{
					TripId:      "trip-789",
					BookedSeats: 0,
				},
			},
			wantErr: codes.InvalidArgument,
		},
		{
			name: "invalid BookedSeats <= 0",
			dto: &dtos.BookAddRequestDTO{
				BookTripRequest: &pb.BookTripRequest{
					TripId:      "trip-789",
					BookedSeats: -1,
				},
			},
			wantErr: codes.InvalidArgument,
		},
		{
			name: "valid request",
			dto: &dtos.BookAddRequestDTO{
				BookTripRequest: &pb.BookTripRequest{
					TripId:      "trip-999",
					BookedSeats: 3,
				},
			},
			wantErr: codes.OK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.dto.Validate()
			if tt.wantErr == codes.OK && err != nil {
				t.Errorf("expected no error, got %v", err)
			}
			if tt.wantErr != codes.OK {
				if err == nil {
					t.Errorf("expected error with code %v, got nil", tt.wantErr)
					return
				}
				st, ok := status.FromError(err)
				if !ok {
					t.Errorf("expected gRPC status error, got %v", err)
				}
				if st.Code() != tt.wantErr {
					t.Errorf("expected code %v, got %v", tt.wantErr, st.Code())
				}
			}
		})
	}
}
