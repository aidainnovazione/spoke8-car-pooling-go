package daos_test

import (
	"fmt"
	"testing"
	"time"

	"car-pooling-go/internal/models"
	"car-pooling-go/internal/repository"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestBookDAO_ToModelWithRelations(t *testing.T) {
	dao := &repository.BookDAO{
		Book: repository.Book{
			Tenant:            "tenant1",
			Status:            "confirmed",
			PassengerUsername: "user1",
			TripID:            "42",
			CreatedAt:         pgtype.Timestamptz{Time: time.Now()},
			UpdatedAt:         pgtype.Timestamptz{Time: time.Now().Add(1 * time.Hour)},
		},
	}

	model := dao.ToModelWithRelations()

	if model.Tenant != dao.Tenant {
		t.Errorf("expected Tenant %v, got %v", dao.Tenant, model.Tenant)
	}
	if model.Status != models.BookStatus(dao.Status) {
		t.Errorf("expected Status %v, got %v", dao.Status, model.Status)
	}
	if model.Passenger != dao.PassengerUsername {
		t.Errorf("expected Passenger %v, got %v", dao.PassengerUsername, model.Passenger)
	}
	if model.BookedSeats != int(dao.BookedSeats) {
		t.Errorf("expected BookedSeats %v, got %v", dao.BookedSeats, model.BookedSeats)
	}
	if model.Trip.Id != dao.TripID {
		t.Errorf("expected Trip.Id %v, got %v", dao.TripID, model.Trip.Id)
	}
	if !model.CreatedAt.Equal(dao.CreatedAt.Time) {
		t.Errorf("expected CreatedAt %v, got %v", dao.CreatedAt.Time, model.CreatedAt)
	}
	if !model.UpdatedAt.Equal(dao.UpdatedAt.Time) {
		t.Errorf("expected UpdatedAt %v, got %v", dao.UpdatedAt.Time, model.UpdatedAt)
	}
}

func TestBookDAO_ToModel(t *testing.T) {
	dao := &repository.BookDAO{
		Book: repository.Book{
			Tenant:            "tenant2",
			Status:            "pending",
			PassengerUsername: "user2",
			TripID:            "99",
			BookedSeats:       3,
			CreatedAt:         pgtype.Timestamptz{Time: time.Now()},
			UpdatedAt:         pgtype.Timestamptz{Time: time.Now().Add(2 * time.Hour)},
		},
	}

	model := dao.ToModel()

	if model.Tenant != dao.Tenant {
		t.Errorf("expected Tenant %v, got %v", dao.Tenant, model.Tenant)
	}
	if model.Status != models.BookStatus(dao.Status) {
		t.Errorf("expected Status %v, got %v", dao.Status, model.Status)
	}
	if model.Passenger != dao.PassengerUsername {
		t.Errorf("expected Passenger %v, got %v", dao.PassengerUsername, model.Passenger)
	}
	if model.BookedSeats != int(dao.BookedSeats) {
		t.Errorf("expected BookedSeats %v, got %v", dao.BookedSeats, model.BookedSeats)
	}
	if model.TripId != dao.TripID {
		t.Errorf("expected TripId %v, got %v", dao.TripID, model.TripId)
	}
	if model.BookedSeats != int(dao.BookedSeats) {
		t.Errorf("expected BookedSeats %v, got %v", dao.BookedSeats, model.BookedSeats)
	}
	if !model.CreatedAt.Equal(dao.CreatedAt.Time) {
		t.Errorf("expected CreatedAt %v, got %v", dao.CreatedAt.Time, model.CreatedAt)
	}
	if !model.UpdatedAt.Equal(dao.UpdatedAt.Time) {
		t.Errorf("expected UpdatedAt %v, got %v", dao.UpdatedAt.Time, model.UpdatedAt)
	}
}

func TestBookDAO_ToModelWithRelations_ZeroValues(t *testing.T) {
	dao := &repository.BookDAO{}
	model := dao.ToModelWithRelations()
	if model.Tenant != "" {
		t.Errorf("expected empty Tenant, got %v", model.Tenant)
	}
	if model.Status != models.BookStatus("") {
		t.Errorf("expected empty Status, got %v", model.Status)
	}
	if model.Passenger != "" {
		t.Errorf("expected empty Passenger, got %v", model.Passenger)
	}
	if model.Trip.Id != "" {
		t.Errorf("expected empty Trip.Id, got %v", model.Trip.Id)
	}
}

func TestBookDAO_ToModel_ZeroValues(t *testing.T) {
	dao := &repository.BookDAO{}
	model := dao.ToModel()
	if model.Tenant != "" {
		t.Errorf("expected empty Tenant, got %v", model.Tenant)
	}
	if model.Status != models.BookStatus("") {
		t.Errorf("expected empty Status, got %v", model.Status)
	}
	if model.Passenger != "" {
		t.Errorf("expected empty Passenger, got %v", model.Passenger)
	}
	if model.TripId != "" {
		t.Errorf("expected empty TripId, got %v", model.TripId)
	}
	if model.BookedSeats != 0 {
		t.Errorf("expected BookedSeats 0, got %v", model.BookedSeats)
	}
}
func TestBookDAO_ToModelWithRelations_BoundaryValues(t *testing.T) {
	dao := &repository.BookDAO{
		Book: repository.Book{
			Tenant:            "tenant-max",
			Status:            "cancelled",
			PassengerUsername: "user-max",
			TripID:            "999999999999999999999999",
			BookedSeats:       1000,
			CreatedAt:         pgtype.Timestamptz{Time: time.Unix(0, 0)},
			UpdatedAt:         pgtype.Timestamptz{Time: time.Unix(1<<32, 0)},
		},
	}
	model := dao.ToModelWithRelations()
	if model.Tenant != dao.Tenant {
		t.Errorf("expected Tenant %v, got %v", dao.Tenant, model.Tenant)
	}
	if model.Status != models.BookStatus(dao.Status) {
		t.Errorf("expected Status %v, got %v", dao.Status, model.Status)
	}
	if model.Passenger != dao.PassengerUsername {
		t.Errorf("expected Passenger %v, got %v", dao.PassengerUsername, model.Passenger)
	}
	if model.Trip.Id != dao.TripID {
		t.Errorf("expected Trip.Id %v, got %v", dao.TripID, model.Trip.Id)
	}
	if !model.CreatedAt.Equal(dao.CreatedAt.Time) {
		t.Errorf("expected CreatedAt %v, got %v", dao.CreatedAt.Time, model.CreatedAt)
	}
	if !model.UpdatedAt.Equal(dao.UpdatedAt.Time) {
		t.Errorf("expected UpdatedAt %v, got %v", dao.UpdatedAt.Time, model.UpdatedAt)
	}
}

func TestBookDAO_ToModelWithRelations_Stress(t *testing.T) {
	for i := 0; i < 10000; i++ {
		dao := &repository.BookDAO{
			Book: repository.Book{
				Tenant:            fmt.Sprintf("tenant%d", i),
				Status:            "confirmed",
				PassengerUsername: fmt.Sprintf("user%d", i),
				TripID:            fmt.Sprintf("%d", i),
				BookedSeats:       int32(i % 10),
				CreatedAt:         pgtype.Timestamptz{Time: time.Now()},
				UpdatedAt:         pgtype.Timestamptz{Time: time.Now()},
			},
		}
		model := dao.ToModelWithRelations()
		if model.Tenant != dao.Tenant {
			t.Fatalf("iteration %d: expected Tenant %v, got %v", i, dao.Tenant, model.Tenant)
		}
		if model.Status != models.BookStatus(dao.Status) {
			t.Fatalf("iteration %d: expected Status %v, got %v", i, dao.Status, model.Status)
		}
		if model.Passenger != dao.PassengerUsername {
			t.Fatalf("iteration %d: expected Passenger %v, got %v", i, dao.PassengerUsername, model.Passenger)
		}
		if model.Trip.Id != dao.TripID {
			t.Fatalf("iteration %d: expected Trip.Id %v, got %v", i, dao.TripID, model.Trip.Id)
		}
	}
}

func TestBookDAO_ToModelWithRelations_NilDAO(t *testing.T) {
	var dao *repository.BookDAO
	defer func() {
		if r := recover(); r == nil {
			t.Errorf("expected panic when calling ToModelWithRelations on nil DAO")
		}
	}()
	_ = dao.ToModelWithRelations()
}
