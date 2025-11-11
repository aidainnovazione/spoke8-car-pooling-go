package controller

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/models"
	"car-pooling-go/internal/pb"
	"car-pooling-go/internal/service"
	"car-pooling-go/pkg/authz"
	"car-pooling-go/pkg/logger"
	notificationclient "car-pooling-go/pkg/notification-client"
	"context"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type TripController struct {
	pb.UnimplementedTripServiceServer

	// services
	bookService        *service.BookService
	tripService        *service.TripService
	vehicleService     *service.VehicleService
	notificationClient *notificationclient.NotificationClient

	// logs
	lc logger.Logger
}

func NewTripController(bookService *service.BookService, tripService *service.TripService, vehicleService *service.VehicleService, lc logger.Logger, nc *notificationclient.NotificationClient) *TripController {
	return &TripController{
		bookService:        bookService,
		tripService:        tripService,
		vehicleService:     vehicleService,
		lc:                 lc,
		notificationClient: nc,
	}
}

// POST
func (c *TripController) AddTrip(ctx context.Context, req *pb.AddTripRequest) (*pb.TripResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// validate url
	if req == nil {
		c.lc.Error("Trip body is missing or invalid")
		return nil, status.Error(codes.InvalidArgument, "Trip body is missing or invalid")
	}

	// wrap request
	requestDto := dtos.AddTripRequestDTO{req}

	// validate payload
	if err := requestDto.Validate(); err != nil {
		c.lc.Error("Validation failed for AddTripRequest", "error", err)
		return nil, err
	}

	vehicle, err := c.vehicleService.GetVehicle(ctx, req.VehicleId)
	if err != nil {
		c.lc.Error("Failed to get vehicle", "error", err)
		return nil, err
	}

	if requestDto.AvailableSeats > vehicle.Seats {
		c.lc.Error("available seats exceed vehicle capacity")
		return nil, status.Error(codes.InvalidArgument, "available seats exceed vehicle capacity")
	}

	// status by default is SCHEDULED
	addTripModel := *requestDto.ToModel()
	addTripModel.Status = models.SCHEDULED

	// logic
	created, err := c.tripService.CreateUserTrip(ctx, addTripModel)
	if err != nil {
		c.lc.Error("Failed to create trip", "error", err)
		return nil, err
	}

	// prepare response
	createdDto := dtos.TripDTO{}
	createdDto.FromModel(created)

	// output
	return &pb.TripResponse{
		Message: "Trip created successfully",
		Trip:    createdDto.Trip,
	}, nil
}

// GET
func (c *TripController) GetUserTrips(ctx context.Context, req *pb.GetUserTripsRequest) (*pb.MultiTripResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// logic
	trips, err := c.tripService.GetUserTrips(ctx)
	if err != nil {
		return nil, err
	}

	// prepare response
	var tripDtos []*pb.Trip
	for _, trip := range *trips {
		dto := dtos.TripDTO{}
		dto.FromModel(&trip)
		tripDtos = append(tripDtos, dto.Trip)
	}

	// output
	return &pb.MultiTripResponse{
		Message: "trips retrieved successfully",
		Trips:   tripDtos,
	}, nil
}

func (c *TripController) GetTrip(ctx context.Context, req *pb.GetTripRequest) (*pb.TripResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// validate url param
	if req.Id == "" {
		c.lc.Error("Trip ID is missing")
		return nil, status.Error(codes.InvalidArgument, "Trip ID is missing")
	}

	tripId := req.Id

	// logic
	got, err := c.tripService.GetTrip(ctx, tripId)
	if err != nil {
		return nil, err
	}

	// prepare response
	gotDto := dtos.TripDTO{}
	gotDto.FromModel(got)

	// output
	return &pb.TripResponse{
		Message: "Trip retrieved successfully",
		Trip:    gotDto.Trip,
	}, nil
}

func (c *TripController) SearchTrip(ctx context.Context, req *pb.SearchTripRequest) (*pb.SearchTripResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	requestDto := dtos.SearchTripRequestDTO{
		SearchTripRequest: req,
	}

	// validate
	if err := requestDto.Validate(); err != nil {
		c.lc.Error("Validation failed for SearchTripRequest", "error", err)
		return nil, err
	}

	// logic
	searchedTrips, err := c.tripService.SearchTrips(ctx, *requestDto.ToModel())
	if err != nil {
		c.lc.Error("Failed to search trips", "error", err)
		return nil, err
	}

	// prepare responses
	var tripResponses []*pb.SearchTripResponsePayload
	for _, trip := range searchedTrips {
		dto := dtos.SearchTripResponseDTO{}
		dto.FromModel(trip)
		tripResponses = append(tripResponses, dto.SearchTripResponsePayload)
	}

	// output
	return &pb.SearchTripResponse{
		Message: "trips retrieved successfully",
		Trips:   tripResponses,
	}, nil
}

// PUT
func (c *TripController) UpdateTrip(ctx context.Context, req *pb.UpdateTripRequest) (*pb.TripResponse, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// validate url
	if req == nil {
		c.lc.Error("Trip body is missing or invalid")
		return nil, status.Error(codes.InvalidArgument, "Trip body is missing or invalid")
	}

	// wrap request
	requestDto := dtos.UpdateTripRequestDTO{req}

	// validate payload
	if err := requestDto.Validate(); err != nil {
		c.lc.Error("Validation failed for UpdateTripRequest", "error", err)
		return nil, err
	}

	// merge old trip with updated data
	trip, err := c.tripService.GetTrip(ctx, req.Id)
	if err != nil {
		c.lc.Error("Failed to get trip", "error", err)
		return nil, err
	}
	tripToUpdate := *requestDto.ToModel(*trip)

	// check available seats within vehicle seats
	vehicle, err := c.vehicleService.GetVehicle(ctx, *&trip.Vehicle.Id)
	if err != nil {
		c.lc.Error("Failed to get vehicle", "error", err)
		return nil, err
	}

	if tripToUpdate.AvailableSeats > vehicle.Seats {
		c.lc.Error("available seats exceed vehicle capacity")
		return nil, status.Error(codes.InvalidArgument, "available seats exceed vehicle capacity")
	}

	// logic
	updated, err := c.tripService.UpdateUserTrip(ctx, tripToUpdate)
	if err != nil {
		c.lc.Error("Failed to update trip", "error", err)
		return nil, err
	}

	// prepare response
	updatedDto := dtos.TripDTO{}
	updatedDto.FromModel(updated)

	if c.bookService != nil && c.notificationClient != nil {
		confirmedBooks, err := c.bookService.GetConfirmedTripBooks(ctx, updated.Id)
		if err != nil {
			c.lc.Warnf("failed to fetch confirmed bookings for trip %s: %v", updated.Id, err)
		} else {
			incomingMD, _ := metadata.FromIncomingContext(ctx)
			grpcCtx := metadata.NewOutgoingContext(ctx, incomingMD)

			for _, book := range confirmedBooks {
				notif := models.Notification{
					Recipient: book.Passenger,
					Tenant:    user.Owner,
					Title:     "Aggiornamento del viaggio",
					Body:      fmt.Sprintf("Il viaggio da %s a %s è stato aggiornato.", updated.From.DisplayName, updated.To.DisplayName),
					Data: map[string]interface{}{
						"tripId": updated.Id,
						"type":   "car-pooling",
						"action": "update",
					},
				}

				success, err := c.notificationClient.SendPushToUser(grpcCtx, notif)
				if err != nil || !success {
					c.lc.Warnf("failed to send push notification to passenger %s: %v", book.Passenger, err)
				}
			}
		}
	}

	// output
	return &pb.TripResponse{
		Message: "Trip updated successfully",
		Trip:    updatedDto.Trip,
	}, nil
}

// DELETE
func (c *TripController) DeleteTrip(ctx context.Context, req *pb.DeleteTripRequest) (*pb.TripShortResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// validate url param
	if req.Id == "" {
		c.lc.Error("Trip ID is missing")
		return nil, status.Error(codes.InvalidArgument, "Trip ID is missing")
	}

	id := req.Id

	tripBooks, err := c.bookService.GetTripBooks(ctx, id)
	if err != nil {
		c.lc.Error("Failed to get trip books", "error", err)
		return nil, err
	}

	// logic
	var message string
	var deleted *models.Trip

	// if involved books exist
	if len(tripBooks) > 0 {
		// soft delete
		c.lc.Warn("Trip has active bookings", "tripId", id)

		trip, err := c.tripService.GetTrip(ctx, id)
		if err != nil {
			c.lc.Error("Failed to get trip", "error", err)
			return nil, err
		}
		// soft delete if book requests already exist
		trip.Status = models.CANCELLED

		message = "trip marked as deleted"
		deleted, err = c.tripService.UpdateUserTrip(ctx, *trip)
	} else {
		// hard delete
		message = "trip permanently deleted"
		deleted, err = c.tripService.DeleteTrip(ctx, id)
		if err != nil {
			c.lc.Error("Failed to delete trip", "error", err)
			return nil, err
		}
	}

	// prepare response
	deletedDto := dtos.TripDTO{}
	deletedDto.FromModel(deleted)

	// output
	return &pb.TripShortResponse{
		Message: message,
		TripId:  deletedDto.Trip.Id,
	}, nil
}
