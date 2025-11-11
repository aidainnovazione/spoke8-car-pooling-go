package controller

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"car-pooling-go/internal/service"
	"car-pooling-go/pkg/authz"
	"car-pooling-go/pkg/logger"
	"context"

	"golang.org/x/exp/slices"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BookController struct {
	pb.UnimplementedBookServiceServer
	bookService *service.BookService
	tripService *service.TripService
	lc          logger.Logger
}

func NewBookController(bookService *service.BookService, tripService *service.TripService, lc logger.Logger) *BookController {
	return &BookController{
		bookService: bookService,
		tripService: tripService,
		lc:          lc,
	}
}

// POST
func (c *BookController) BookTrip(ctx context.Context, req *pb.BookTripRequest) (*pb.BookResponse, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// wrap request
	requestDto := dtos.BookAddRequestDTO{
		BookTripRequest: req,
	}

	// validate payload
	if err := requestDto.Validate(); err != nil {
		c.lc.Error("Validation failed for BookTripRequest", "error", err)
		return nil, err
	}
	c.lc.Debugf("book request payload validated successfully")

	// logic

	bookRequestModel := requestDto.ToModel()

	// 1. validation
	// 1a. check if trip exists
	trip, err := c.tripService.GetTrip(ctx, bookRequestModel.TripId)
	if err != nil {
		c.lc.Error("Trip not found", "error", err)
		return nil, err
	}

	// 1b. check if user is not the driver
	if user.Owner != trip.Tenant {
		c.lc.Error("user not allowed to access the tenant resource")
		return nil, status.Error(codes.NotFound, "trip not found")
	}

	// 1c. check if user is the driver
	if user.Username == trip.Driver {
		c.lc.Error("Driver cannot book their own trip", "driver", trip.Driver, "tripId", bookRequestModel.TripId)
		return nil, status.Error(codes.PermissionDenied, "driver cannot book their own trip")
	}

	// 1d. check already booked seats
	alreadyBookedSeats, err := c.bookService.GetAlreadyBookedSeats(ctx, bookRequestModel.TripId)
	if err != nil {
		c.lc.Error("Failed to get already booked seats", "error", err)
		return nil, status.Error(codes.Internal, "failed to get already booked seats")
	}

	// 1e. if there are no enough confirmed seats, return an error
	if alreadyBookedSeats+int32(bookRequestModel.BookedSeats) > trip.AvailableSeats {
		c.lc.Error("Not enough available seats for booking", "availableSeats", trip.AvailableSeats, "requestedSeats", bookRequestModel.BookedSeats)
		return nil, status.Error(codes.InvalidArgument, "not enough available seats for booking")
	}
	c.lc.Debugf("Available seats: %d, already booked seats: %d, requested seats: %d", trip.AvailableSeats, alreadyBookedSeats, bookRequestModel.BookedSeats)

	// 2. ADD passenger book request
	book, err := c.bookService.BookTrip(ctx, bookRequestModel)
	if err != nil {
		c.lc.Error("Failed to book trip", "error", err)
		return nil, err
	}
	c.lc.Debugf("trip booked successfully for trip ID: %s, booked seats: %d (tenant ID: %s)", bookRequestModel.TripId, bookRequestModel.BookedSeats, trip.Tenant)

	// prepare response
	tripDto := dtos.TripDTO{}
	tripDto.FromModel(trip)

	bookDto := dtos.BookDTO{}
	bookDto.FromModel(book)

	// output
	return &pb.BookResponse{
		Message: "Book request added successfully",
		Book:    bookDto.Book,
	}, nil

}
func (c *BookController) ProcessTripBook(ctx context.Context, req *pb.ProcessTripBookRequest) (*pb.BookWithRelationsResponse, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// wrap request
	requestDto := dtos.BookProcessRequestDTO{
		ProcessTripBookRequest: req,
	}

	// validate payload
	if err := requestDto.Validate(); err != nil {
		c.lc.Error("Validation failed for ProcessTripBookRequest", "error", err)
		return nil, err
	}
	c.lc.Debugf("process book request payload validated successfully")

	processModel := requestDto.ToModel()
	processModel.Tenant = user.Owner

	// logic
	// 1a. check if passenger book request exists
	_, err = c.bookService.GetTripBook(ctx, processModel.TripId, processModel.PassengerId)
	if err != nil {
		c.lc.Error("Passenger book request not found", "error", err)
		return nil, err
	}

	// 1b. get booked trip details
	trip, err := c.tripService.GetTrip(ctx, processModel.TripId)
	if err != nil {
		c.lc.Error("Trip not found", "error", err)
		return nil, err
	}

	// 1c. check input status is valid
	allowedStatuses := []models.BookStatus{"CONFIRMED", "DENIED"}
	if !slices.Contains(allowedStatuses, processModel.Status) {
		c.lc.Error("Invalid book status", "status", processModel.Status, "allowedStatuses", allowedStatuses)
		return nil, status.Errorf(codes.InvalidArgument, "invalid book status: '%s', (accepted: %v)", processModel.Status, allowedStatuses)
	}
	c.lc.Debugf("current book status '%s' is valid for trip ID: %s, passenger ID: %s (tenant ID: %s)", processModel.Status, processModel.TripId, processModel.PassengerId, trip.Tenant)

	// 2. PROCESS driver book revision (update book status)
	book, err := c.bookService.ProcessTripBook(ctx, *trip, processModel.Status, processModel.PassengerId)
	if err != nil {
		c.lc.Error("Failed to process trip booking", "error", err)
		return nil, err
	}
	c.lc.Debugf("trip booking processed successfully for trip ID: %s, status: %s (tenant ID: %s)", processModel.TripId, processModel.Status, trip.Tenant)

	// prepare response
	tripDto := dtos.TripDTO{}
	tripDto.FromModel(trip)

	bookDto := dtos.BookDTO{}
	bookDto.FromModelWithRelations(book)
	bookDto.BookWithRelations.Trip = tripDto.Trip

	// output
	return &pb.BookWithRelationsResponse{
		Message: "Book request processed successfully by the driver",
		Book:    bookDto.BookWithRelations,
	}, nil
}

// GET
func (c *BookController) GetPassengerBooks(ctx context.Context, req *pb.GetPassengerBooksRequest) (*pb.MultiBookWithRelationsResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// logic
	books, err := c.bookService.GetUserBooks(ctx)
	if err != nil {
		c.lc.Error("Failed to get user books", "error", err)
		return nil, err
	}

	// prepare responses
	bookDtos := make([]*pb.BookWithRelations, len(books))
	for i, book := range books {
		bookDto := dtos.BookDTO{}
		bookDto.FromModelWithRelations(&book)
		bookDtos[i] = bookDto.BookWithRelations
	}

	// output
	return &pb.MultiBookWithRelationsResponse{
		Message: "books retrieved successfully",
		Books:   bookDtos,
	}, nil
}

func (c *BookController) GetTripBooks(ctx context.Context, req *pb.GetTripBooksRequest) (*pb.MultiBookResponse, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.lc.Error("User not authenticated", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// validate url
	if req.TripId == "" {
		c.lc.Error("Trip ID is required")
		return nil, status.Error(codes.InvalidArgument, "trip id is required")
	}

	// logic
	// 1a. check if trip exists
	trip, err := c.tripService.GetTrip(ctx, req.TripId)
	if err != nil {
		c.lc.Error("Trip not found", "error", err)
		return nil, err
	}

	// 1b. check if user is the driver
	if user.Owner != trip.Tenant || user.Username != trip.Driver {
		c.lc.Error("User not allowed to view this trip's books", "user", user.Username, "tripId", req.TripId)
		return nil, status.Error(codes.PermissionDenied, "you are not allowed to view this trip's books")
	}

	// 2. logic
	books, err := c.bookService.GetTripBooks(ctx, req.TripId)
	if err != nil {
		c.lc.Error("Failed to get trip books", "error", err)
		return nil, err
	}

	// prepare responses
	bookDtos := make([]*pb.Book, len(books))
	for i, book := range books {
		bookDto := dtos.BookDTO{}
		bookDto.FromModel(&book)
		bookDtos[i] = bookDto.Book
	}

	// output
	return &pb.MultiBookResponse{
		Message: "books retrieved successfully",
		Books:   bookDtos,
	}, nil
}

func (c *BookController) GetConfirmedTripBooks(ctx context.Context, req *pb.GetConfirmedTripBooksRequest) (*pb.MultiBookResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.lc.Error("User not authenticated", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// validate url
	if req.TripId == "" {
		c.lc.Error("Trip ID is required")
		return nil, status.Error(codes.InvalidArgument, "trip id is required")
	}

	// logic

	// 1. logic
	books, err := c.bookService.GetConfirmedTripBooks(ctx, req.TripId)
	if err != nil {
		c.lc.Error("Failed to get trip books", "error", err)
		return nil, err
	}

	// prepare responses
	bookDtos := make([]*pb.Book, len(books))
	for i, book := range books {
		bookDto := dtos.BookDTO{}
		bookDto.FromModel(&book)
		bookDtos[i] = bookDto.Book
	}

	// output
	return &pb.MultiBookResponse{
		Message: "books retrieved successfully",
		Books:   bookDtos,
	}, nil
}

// DELETE
func (c *BookController) DeleteTripBook(ctx context.Context, req *pb.DeleteTripBookRequest) (*pb.BookResponse, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// validate url
	if req.TripId == "" {
		c.lc.Error("Trip ID is required")
		return nil, status.Error(codes.InvalidArgument, "trip id is required")
	}

	// check if a book request exists for that trip and that passenger
	_, err = c.bookService.GetTripBook(ctx, req.TripId, user.Username)
	if err != nil {
		c.lc.Error("Failed to get trip book", "error", err)
		return nil, err
	}

	// logic
	// 1a. check if trip exists
	trip, err := c.tripService.GetTrip(ctx, req.TripId)
	if err != nil {
		c.lc.Error("Trip not found", "error", err)
		return nil, err
	}

	// 2. DELETE passenger book request
	deletedBook, err := c.bookService.DeleteTripBook(ctx, req.TripId)
	if err != nil {
		c.lc.Error("Failed to delete trip booking", "error", err)
		return nil, err
	}

	// prepare responses
	tripDto := dtos.TripDTO{}
	tripDto.FromModel(trip)

	bookDto := dtos.BookDTO{}
	bookDto.FromModel(deletedBook)

	// output
	return &pb.BookResponse{
		Message: "Book request deleted successfully",
		Book:    bookDto.Book,
	}, nil
}
