package controller

import (
	"car-pooling-go/internal/dtos"
	"car-pooling-go/internal/pb"
	"car-pooling-go/internal/service"
	"car-pooling-go/pkg/authz"
	"car-pooling-go/pkg/logger"
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type VehicleController struct {
	pb.UnimplementedVehicleServiceServer
	vehicleService *service.VehicleService
	lc             logger.Logger
}

func NewVehicleController(vehicleService *service.VehicleService, lc logger.Logger) *VehicleController {
	return &VehicleController{
		vehicleService: vehicleService,
		lc:             lc,
	}
}

// POST
func (c *VehicleController) AddUserVehicle(ctx context.Context, req *pb.AddVehicleRequest) (*pb.VehicleResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// wrap request payload
	requestDto := dtos.AddVehicleRequestDTO{req}

	// validate payload
	if err := requestDto.Validate(); err != nil {
		c.lc.Error("Validation failed for AddUserVehicleRequest", "error", err)
		return nil, err
	}

	// logic
	created, err := c.vehicleService.CreateUserVehicle(ctx, *requestDto.ToModel())
	if err != nil {
		return nil, err
	}

	// prepare response
	createdDto := dtos.VehicleDTO{}
	createdDto.FromModel(created)

	// output
	return &pb.VehicleResponse{
		Message: "Vehicle created successfully",
		Vehicle: createdDto.Vehicle,
	}, nil
}

// GET
func (c *VehicleController) GetUserVehicle(ctx context.Context, req *pb.GetVehicleRequest) (*pb.VehicleResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// validate url params
	if req.Id == "" {
		c.lc.Error("Vehicle ID is missing")
		return nil, status.Error(codes.InvalidArgument, "vehicle ID is missing")
	}

	// logic
	vehicle, err := c.vehicleService.GetVehicle(ctx, req.Id)
	if err != nil {
		c.lc.Error("Failed to get vehicle", "error", err)
		return nil, err
	}

	// prepare response
	dto := dtos.VehicleDTO{}
	dto.FromModel(vehicle)

	// output
	return &pb.VehicleResponse{
		Message: "vehicle retrieved successfully",
		Vehicle: dto.Vehicle,
	}, nil
}

func (c *VehicleController) GetUserVehicles(ctx context.Context, req *pb.GetVehiclesRequest) (*pb.MultiVehicleResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// get user vehicle list
	vehicles, err := c.vehicleService.ListVehicles(ctx)
	if err != nil {
		c.lc.Error("Failed to list vehicles", "error", err)
		return nil, err
	}

	// prepare responses
	response := &pb.MultiVehicleResponse{}
	response.Message = "vehicles retrieved successfully"
	for _, vehicle := range vehicles {
		dto := dtos.VehicleDTO{}
		dto.FromModel(&vehicle)
		response.Vehicles = append(response.Vehicles, dto.Vehicle)
	}

	// output
	return response, nil
}

// PUT
func (c *VehicleController) UpdateUserVehicle(ctx context.Context, req *pb.UpdateVehicleRequest) (*pb.VehicleResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	//
	if req == nil {
		c.lc.Error("vehicle body is missing or invalid")
		return nil, status.Error(codes.InvalidArgument, "vehicle body is missing or invalid")
	}
	requestDto := dtos.UpdateVehicleRequestDTO{req}

	// validate
	if err := requestDto.Validate(); err != nil {
		c.lc.Error("Validation failed for UpdateVehicleRequest", "error", err)
		return nil, err
	}

	// get user info from jwt
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		c.lc.Error("Failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	got, err := c.vehicleService.GetVehicle(ctx, requestDto.Id)
	if err != nil {
		c.lc.Error("Failed to get vehicle", "error", err)
		return nil, err
	}

	// check if user is authorized to update vehicle
	if got.Tenant != user.Owner || got.Username != user.Username {
		c.lc.Error("user is not authorized to update this vehicle", "error", err)
		return nil, status.Error(codes.PermissionDenied, "user not authorized to update this vehicle")
	}

	// merge old vehicle data with new data
	oldVehicleData, err := c.vehicleService.GetVehicle(ctx, requestDto.Id)
	if err != nil {
		c.lc.Error("Failed to get vehicle", "error", err)
		return nil, err
	}

	updated, err := c.vehicleService.UpdateUserVehicle(ctx, *requestDto.ToModel(*oldVehicleData))
	if err != nil {
		c.lc.Error("Failed to update vehicle", "error", err)
		return nil, err
	}

	updatedDto := dtos.VehicleDTO{}
	updatedDto.FromModel(updated)
	return &pb.VehicleResponse{
		Message: "Vehicle updated successfully",
		Vehicle: updatedDto.Vehicle,
	}, nil
}

// DELETE
func (c *VehicleController) DeleteUserVehicle(ctx context.Context, req *pb.DeleteVehicleRequest) (*pb.VehicleShortResponse, error) {
	// get session user from jwt data in context
	_, err := authz.GetUserFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	deleted, err := c.vehicleService.DeleteVehicle(ctx, req.Id)
	if err != nil {
		c.lc.Error("Failed to delete vehicle", "error", err)
		return nil, err
	}
	dto := dtos.VehicleDTO{}
	dto.FromModel(deleted)
	return &pb.VehicleShortResponse{
		Message:   "Vehicle removed successfully",
		VehicleId: dto.Vehicle.Id,
	}, nil
}
