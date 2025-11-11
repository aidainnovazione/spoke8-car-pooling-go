package repository

import (
	"car-pooling-go/internal/models"
)

type BookDAO struct {
	Book
}

func (dao *BookDAO) ToModelWithRelations() models.BookWithRelations {

	return models.BookWithRelations{
		Tenant:    dao.Tenant,
		Status:    models.BookStatus(dao.Status),
		Passenger: dao.PassengerUsername,
		Trip: models.Trip{
			Id: dao.TripID,
		},
		BookedSeats: int(dao.BookedSeats),
		StartIndex:  int(dao.StartIndex),
		EndIndex:    int(dao.EndIndex),
		CreatedAt:   dao.CreatedAt.Time,
		UpdatedAt:   dao.UpdatedAt.Time,
	}
}

func (dao *BookDAO) ToModel() models.Book {

	return models.Book{
		Tenant:      dao.Tenant,
		Status:      models.BookStatus(dao.Status),
		Passenger:   dao.PassengerUsername,
		TripId:      dao.TripID,
		BookedSeats: int(dao.BookedSeats),
		StartIndex:  int(dao.StartIndex),
		EndIndex:    int(dao.EndIndex),
		CreatedAt:   dao.CreatedAt.Time,
		UpdatedAt:   dao.UpdatedAt.Time,
	}
}
