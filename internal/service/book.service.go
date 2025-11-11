package service

import (
	"context"
	"fmt"

	"car-pooling-go/internal/models"
	"car-pooling-go/internal/repository"
	"car-pooling-go/pkg/authz"
	"car-pooling-go/pkg/logger"
	notificationclient "car-pooling-go/pkg/notification-client"

	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type BookService struct {
	repo               *repository.Queries
	lc                 logger.Logger
	notificationClient *notificationclient.NotificationClient
}

func NewBookService(repo *repository.Queries, lc logger.Logger, nc *notificationclient.NotificationClient) *BookService {
	return &BookService{
		repo:               repo,
		lc:                 lc,
		notificationClient: nc,
	}
}

/*
GetUserBooks retrieves all trip book requests for the authenticated user.
*/
func (s *BookService) GetUserBooks(ctx context.Context) ([]models.BookWithRelations, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// get all book requests for the user
	books, err := s.repo.GetUserBooks(ctx, repository.GetUserBooksParams{
		Tenant:            user.Owner,
		PassengerUsername: user.Username,
	})
	if err != nil {
		s.lc.Errorf("failed to get books", "error", err)
		return nil, s.handlePgError(err)
	}

	// convert dao to model
	dao := &repository.BookWithTripDAO{
		Multiple: books,
	}
	return dao.ToModels(), nil
}

/*
GetTripBook retrieves the list of trip book request by trip ID (for drivers only).
*/
func (s *BookService) GetTripBooks(ctx context.Context, tripId string) ([]models.Book, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	_, err = s.repo.GetTrip(ctx, repository.GetTripParams{
		ID:     tripId,
		Tenant: user.Owner,
	})
	if err != nil {
		s.lc.Errorf("failed to get trip", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "trip not found")
		}
		return nil, s.handlePgError(err)
	}

	// check if the books request is present, if not return an error
	books, err := s.repo.GetTripBooks(ctx, repository.GetTripBooksParams{
		TripID: tripId,
		Tenant: user.Owner,
	})
	if err != nil {
		s.lc.Errorf("failed to get trip book request", "error", err)
		if err.Error() == "no rows in result set" {
			return []models.Book{}, nil
		}
		return nil, s.handlePgError(err)
	}

	// convert model dao to model
	var models []models.Book
	for _, b := range books {
		dao := &repository.BookDAO{
			Book: b,
		}
		model := dao.ToModel()
		models = append(models, model)
	}
	return models, nil
}

/*
GetConfirmedTripBook retrieves the list of confirmed trip book request by trip ID (for drivers only).
*/
func (s *BookService) GetConfirmedTripBooks(ctx context.Context, tripId string) ([]models.Book, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	_, err = s.repo.GetTrip(ctx, repository.GetTripParams{
		ID:     tripId,
		Tenant: user.Owner,
	})
	if err != nil {
		s.lc.Errorf("failed to get trip", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "trip not found")
		}
		return nil, s.handlePgError(err)
	}

	// check if the books request is present, if not return an error
	books, err := s.repo.GetConfirmedTripBooks(ctx, repository.GetConfirmedTripBooksParams{
		TripID: tripId,
		Tenant: user.Owner,
	})
	if err != nil {
		s.lc.Errorf("failed to get trip book request", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "passenger book request not found")
		}
		return nil, s.handlePgError(err)
	}

	// convert model dao to model
	var models []models.Book
	for _, b := range books {
		dao := &repository.BookDAO{
			Book: b,
		}
		model := dao.ToModel()
		models = append(models, model)
	}
	return models, nil
}

/*
GetTripBook retrieves a trip book request by trip ID and passenger username.
*/
func (s *BookService) GetTripBook(ctx context.Context, tripId string, passengerId string) (*models.BookWithRelations, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// check if the book request is present, if not return an error
	book, err := s.repo.GetTripBook(ctx, repository.GetTripBookParams{
		TripID:            tripId,
		Tenant:            user.Owner,
		PassengerUsername: passengerId,
	})
	if err != nil {
		s.lc.Errorf("failed to get trip book request", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "passenger book request not found")
		}
		return nil, s.handlePgError(err)
	}

	// convert model dao to model
	dao := &repository.BookDAO{
		Book: book,
	}
	model := dao.ToModelWithRelations()
	return &model, nil
}

/*
BookTrip books a trip for the authenticated user.
*/
func (s *BookService) BookTrip(ctx context.Context, bookTripModel models.BookTripRequest) (*models.Book, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	trip, err := s.repo.GetTrip(ctx, repository.GetTripParams{
		ID:     bookTripModel.TripId,
		Tenant: user.Owner,
	})
	if err != nil {
		s.lc.Errorf("failed to get trip", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "trip not found")
		}
		return nil, s.handlePgError(err)
	}

	book, err := s.repo.AddBookRequest(ctx, repository.AddBookRequestParams{
		Status:            "PENDING",
		BookedSeats:       int32(bookTripModel.BookedSeats),
		StartIndex:        int32(bookTripModel.StartIndex),
		EndIndex:          int32(bookTripModel.EndIndex),
		Tenant:            user.Owner,
		PassengerUsername: user.Username,
		TripID:            bookTripModel.TripId,
	})
	if err != nil {
		s.lc.Errorf("failed to add book request", "error", err)
		return nil, s.handlePgError(err)
	}

	// convert model dao to model
	dao := &repository.BookDAO{
		Book: book,
	}
	model := dao.ToModel()

	incomingMD, _ := metadata.FromIncomingContext(ctx)
	grpcCtx := metadata.NewOutgoingContext(ctx, incomingMD)

	notif := models.Notification{
		Recipient: trip.DriverUsername,
		Tenant:    user.Owner,
		Title:     "Nuova richiesta prenotazione viaggio",
		Body:      fmt.Sprintf("%s vuole prenotare %d posti sul tuo viaggio da %s a %s.", user.Username, bookTripModel.BookedSeats, trip.FromDisplayName, trip.ToDisplayName),
		Data: map[string]interface{}{
			"tripId":    bookTripModel.TripId,
			"passenger": user.Username,
			"type":      "car-pooling",
			"action":    "request",
		},
	}

	// Send notification to driver
	if s.notificationClient != nil {
		success, err := s.notificationClient.SendPushToUser(grpcCtx, notif)
		if err != nil || !success {
			s.lc.Warnf("failed to send push notification to driver: %v", err)
		}
	}

	// sebd ni
	return &model, nil
}

/*
ProcessTripBook processes a trip booking. (e.g., confirm booking, deny booking, notify user, etc.)
*/
func (s *BookService) ProcessTripBook(ctx context.Context, trip models.Trip, bookStatus models.BookStatus, passengerId string) (*models.BookWithRelations, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// check if the user is the driver of the trip, if not deny the request
	if trip.Tenant != user.Owner || trip.Driver != user.Username {
		return nil, status.Error(codes.PermissionDenied,
			fmt.Sprintf("the current user is not the owner of the trip (tenant='%s', driver='%s')", user.Owner, trip.Driver))
	}

	// update the request with driver decision (e.g., confirm, deny, etc.)
	updatedBookRequest, err := s.repo.ProcessRequest(ctx, repository.ProcessRequestParams{
		Tenant:            user.Owner,
		PassengerUsername: passengerId,
		TripID:            trip.Id,
		Status:            string(bookStatus),
	})
	if err != nil {
		s.lc.Errorf("failed to process book request", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "passenger book request not found")
		}
		return nil, s.handlePgError(err)
	}

	// convert model dao to model
	dao := &repository.BookDAO{
		Book: updatedBookRequest,
	}
	model := dao.ToModelWithRelations()

	if s.notificationClient != nil {
		var title, body string

		switch bookStatus {
		case models.ACCEPTED:
			title = "Prenotazione accettata"
			body = fmt.Sprintf("La tua prenotazione per il viaggio da %s a %s è stata accettata da %s.", trip.From.DisplayName, trip.To.DisplayName, user.Username)
		case models.REJECTED:
			title = "Prenotazione rifiutata"
			body = fmt.Sprintf("La tua prenotazione per il viaggio da %s a %s è stata rifiutata da %s.", trip.From.DisplayName, trip.To.DisplayName, user.Username)
		}

		if title != "" && body != "" {
			notif := models.Notification{
				Recipient: updatedBookRequest.PassengerUsername,
				Tenant:    user.Owner,
				Title:     title,
				Body:      body,
				Data: map[string]interface{}{
					"tripId": trip.Id,
					"driver": trip.Driver,
					"type":   "car-pooling",
					"action": string(bookStatus),
				},
			}

			incomingMD, _ := metadata.FromIncomingContext(ctx)
			grpcCtx := metadata.NewOutgoingContext(ctx, incomingMD)

			success, err := s.notificationClient.SendPushToUser(grpcCtx, notif)
			if err != nil || !success {
				s.lc.Warnf("failed to send push notification to passenger: %v", err)
			}
		}
	}

	return &model, nil
}

/*
DeleteTripBook retires a trip booking.
*/
func (s *BookService) DeleteTripBook(ctx context.Context, bookId string) (*models.Book, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// check if the book request is present, if not return an error
	book, err := s.repo.GetTripBook(ctx, repository.GetTripBookParams{
		Tenant:            user.Owner,
		PassengerUsername: user.Username,
		TripID:            bookId,
	})
	if err != nil {
		s.lc.Errorf("failed to delete book request", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "passenger book request not found")
		}
		return nil, s.handlePgError(err)
	}

	// DELETE the trip book request
	deletedBook, err := s.repo.DeleteBook(ctx, repository.DeleteBookParams{
		Tenant:            user.Owner,
		PassengerUsername: user.Username,
		TripID:            book.TripID,
	})
	if err != nil {
		s.lc.Errorf("failed to delete trip book request", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "passenger book request not found")
		}
		return nil, s.handlePgError(err)
	}

	// convert model dao to model
	dao := &repository.BookDAO{
		Book: deletedBook,
	}
	model := dao.ToModel()

	if s.notificationClient != nil {
		trip, err := s.repo.GetTrip(ctx, repository.GetTripParams{
			ID:     book.TripID,
			Tenant: user.Owner,
		})
		if err == nil {
			notif := models.Notification{
				Recipient: trip.DriverUsername,
				Tenant:    user.Owner,
				Title:     "Prenotazione annullata",
				Body:      fmt.Sprintf("%s ha annullato la sua prenotazione per il viaggio da %s a %s.", user.Username, trip.FromDisplayName, trip.ToDisplayName),
				Data: map[string]interface{}{
					"tripId":    book.TripID,
					"passenger": user.Username,
					"type":      "car-pooling",
					"action":    "cancel",
				},
			}

			incomingMD, _ := metadata.FromIncomingContext(ctx)
			grpcCtx := metadata.NewOutgoingContext(ctx, incomingMD)

			success, err := s.notificationClient.SendPushToUser(grpcCtx, notif)
			if err != nil || !success {
				s.lc.Warnf("failed to send push notification to driver about booking cancellation: %v", err)
			}
		}
	}

	return &model, nil
}

func (s *BookService) GetAlreadyBookedSeats(ctx context.Context, tripId string) (int32, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return 0, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// get the already booked seats for the trip
	bookedSeats, err := s.repo.GetAlreadyBookedSeats(ctx, repository.GetAlreadyBookedSeatsParams{
		Tenant: user.Owner,
		TripID: tripId,
	})
	if err != nil {
		s.lc.Errorf("failed to get already booked seats", "error", err)
		return 0, s.handlePgError(err)
	}

	bookedSeatsInt := bookedSeats.(int64)
	return int32(bookedSeatsInt), nil
}

func (s *BookService) handlePgError(err error) error {
	pgErr, ok := err.(*pgconn.PgError)
	if !ok {
		s.lc.Errorf("unexpected error type", "error", err)
		return status.Error(codes.Internal, err.Error())
	}
	code := pgErr.Code
	switch code {
	// unique_violation
	case "23505":
		return status.Error(codes.AlreadyExists, "book already exists")
	// foreign_key_violation
	case "23503":
		return status.Error(codes.Internal, "relation constraint on related entity")
	// not_null_violation
	case "23502":
		return status.Error(codes.InvalidArgument, "missing required fields")
		// check_violation
	case "23514":
		return status.Error(codes.InvalidArgument, "check constraint violation")
	// string_data_right_truncation
	case "22001":
		return status.Error(codes.InvalidArgument, "string too long for field")
	// numeric_value_out_of_range
	case "22003":
		return status.Error(codes.InvalidArgument, "numeric value out of range")
	// invalid_datetime_format
	case "22007":
		return status.Error(codes.InvalidArgument, "invalid date/time format")
	// datetime_field_overflow
	case "22008":
		return status.Error(codes.InvalidArgument, "date/time field overflow")
	// exclusion_violation
	case "23504":
		return status.Error(codes.FailedPrecondition, "exclusion constraint violation")
	// generic error
	default:
		return status.Errorf(codes.Internal, "%s", err.Error())
	}
}
