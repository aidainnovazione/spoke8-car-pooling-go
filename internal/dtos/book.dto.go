package dtos

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type BookDTO struct {
	*pb.Book
	*pb.BookWithRelations
}

func (t *BookDTO) FromModelWithRelations(model *models.BookWithRelations) {
	if model == nil {
		return
	}
	// get trip dto
	tripDto := &TripDTO{}
	tripDto.FromModel(&model.Trip)

	// create book dto
	t.BookWithRelations = &pb.BookWithRelations{
		Passenger:   model.Passenger,
		Trip:        tripDto.Trip,
		Status:      string(model.Status),
		BookedSeats: int32(model.BookedSeats),
		StartIndex:  int32(model.StartIndex),
		EndIndex:    int32(model.EndIndex),
		// date tracker
		CreatedAt: timestamppb.New(model.CreatedAt),
		UpdatedAt: timestamppb.New(model.UpdatedAt),
	}
}

func (t *BookDTO) FromModel(model *models.Book) {
	if model == nil {
		return
	}

	// create book dto
	t.Book = &pb.Book{
		Passenger:   model.Passenger,
		TripId:      model.TripId,
		Status:      string(model.Status),
		BookedSeats: int32(model.BookedSeats),
		StartIndex:  int32(model.StartIndex),
		EndIndex:    int32(model.EndIndex),
		// date tracker
		CreatedAt: timestamppb.New(model.CreatedAt),
		UpdatedAt: timestamppb.New(model.UpdatedAt),
	}
}

func (t *BookDTO) ToModel() *models.Book {
	if t.Book == nil {
		return nil
	}

	return &models.Book{
		Passenger:   t.Book.Passenger,
		TripId:      t.Book.TripId,
		Status:      models.BookStatus(t.Book.Status),
		BookedSeats: int(t.Book.BookedSeats),
		StartIndex:  int(t.Book.StartIndex),
		EndIndex:    int(t.Book.EndIndex),
		// date tracker
		CreatedAt: t.Book.CreatedAt.AsTime(),
		UpdatedAt: t.Book.UpdatedAt.AsTime(),
	}
}

func (t *BookDTO) ToModelWithRelations() *models.BookWithRelations {
	if t.BookWithRelations == nil {
		return nil
	}

	tripDto := &TripDTO{
		Trip: t.BookWithRelations.Trip,
	}

	tripModel := tripDto.ToModel()

	return &models.BookWithRelations{
		Passenger:   t.BookWithRelations.Passenger,
		Trip:        *tripModel,
		Status:      models.BookStatus(t.BookWithRelations.Status),
		BookedSeats: int(t.BookWithRelations.BookedSeats),
		StartIndex:  int(t.BookWithRelations.StartIndex),
		EndIndex:    int(t.BookWithRelations.EndIndex),
		// date tracker
		CreatedAt: t.BookWithRelations.CreatedAt.AsTime(),
		UpdatedAt: t.BookWithRelations.UpdatedAt.AsTime(),
	}
}
