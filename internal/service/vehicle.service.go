package service

import (
	"context"

	"car-pooling-go/internal/models"
	"car-pooling-go/internal/repository"
	"car-pooling-go/internal/utils"
	"car-pooling-go/pkg/authz"
	"car-pooling-go/pkg/logger"

	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type VehicleService struct {
	repo *repository.Queries
	lc   logger.Logger
}

func NewVehicleService(repo *repository.Queries, lc logger.Logger) *VehicleService {
	return &VehicleService{repo: repo, lc: lc}
}

func (s *VehicleService) CreateUserVehicle(ctx context.Context, vehicle models.Vehicle) (*models.Vehicle, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	// Convert pb request to model
	photoBytes := []byte(utils.DecodeBase64(vehicle.Photo))
	created, err := s.repo.CreateVehicle(ctx, repository.CreateVehicleParams{
		Make:         vehicle.Make,
		Model:        vehicle.Model,
		Year:         vehicle.Year,
		Color:        vehicle.Color,
		LicensePlate: vehicle.LicensePlate,
		Type:         string(vehicle.Type),
		Seats:        vehicle.Seats,
		FuelType:     string(vehicle.FuelType),
		Ac:           vehicle.Ac,
		Photo:        photoBytes,
		Username:     user.Username,
		Tenant:       user.Owner,
	})
	if err != nil {
		s.lc.Errorf("failed to create vehicle", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "vehicle not found")
		}
		return nil, s.handleError(err)
	}
	// Convert model to
	dao := &repository.VehicleDAO{
		Single: created,
	}
	model := dao.ToModel()
	return &model, nil
}

func (s *VehicleService) GetVehicle(ctx context.Context, id string) (*models.Vehicle, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	result, err := s.repo.GetVehicle(ctx, repository.GetVehicleParams{
		ID:       id,
		Username: user.Username,
		Tenant:   user.Owner,
	})
	if err != nil {
		s.lc.Errorf("failed to get vehicle", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "vehicle not found")
		}
		return nil, s.handleError(err)
	}
	vehicle := repository.VehicleDAO{
		Single: result,
	}
	model := vehicle.ToModel()
	return &model, nil
}

func (s *VehicleService) ListVehicles(ctx context.Context) ([]models.Vehicle, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	vehicles, err := s.repo.GetUserVehicles(ctx, repository.GetUserVehiclesParams{
		Username: user.Username,
		Tenant:   user.Owner,
	})
	if err != nil {
		s.lc.Errorf("failed to get user vehicles", "error", err)
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "vehicle not found")
		}
		return nil, s.handleError(err)
	}
	vehicleList := make([]models.Vehicle, 0, len(vehicles))
	dao := &repository.VehicleDAO{
		Multiple: vehicles,
	}
	vehicleList = dao.ToModels()
	return vehicleList, nil
}

func (s *VehicleService) UpdateUserVehicle(ctx context.Context, vehicle models.Vehicle) (*models.Vehicle, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	photoBytes := []byte(utils.DecodeBase64(vehicle.Photo))
	updated, err := s.repo.UpdateVehicle(ctx, repository.UpdateVehicleParams{
		ID:           vehicle.Id,
		Make:         vehicle.Make,
		Model:        vehicle.Model,
		Year:         vehicle.Year,
		Color:        vehicle.Color,
		LicensePlate: vehicle.LicensePlate,
		Type:         string(vehicle.Type),
		Seats:        vehicle.Seats,
		FuelType:     string(vehicle.FuelType),
		Ac:           vehicle.Ac,
		Photo:        photoBytes,
		Username:     user.Username,
		Tenant:       user.Owner,
	})
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "vehicle not found")
		}
		return nil, s.handleError(err)
	}
	dao := &repository.VehicleDAO{
		Single: updated,
	}
	model := dao.ToModel()
	return &model, nil
}

func (s *VehicleService) DeleteVehicle(ctx context.Context, id string) (*models.Vehicle, error) {
	// get session user from jwt data in context
	user, err := authz.GetUserFromContext(ctx)
	if err != nil {
		s.lc.Errorf("failed to get user from context", "error", err)
		return nil, status.Error(codes.Unauthenticated, "user not authenticated")
	}

	deleted, err := s.repo.DeleteVehicle(ctx, repository.DeleteVehicleParams{
		ID:       id,
		Username: user.Username,
		Tenant:   user.Owner,
	})
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, status.Error(codes.NotFound, "vehicle not found")
		}
		return nil, s.handleError(err)
	}
	dao := &repository.VehicleDAO{
		Single: deleted,
	}
	model := dao.ToModel()
	return &model, nil
}

func (s *VehicleService) handleError(err error) error {
	pgErr, ok := err.(*pgconn.PgError)
	if !ok {
		s.lc.Errorf("unexpected error type", "error", err)
		return status.Error(codes.Internal, err.Error())
	}
	code := pgErr.Code
	switch code {
	// unique_violation
	case "23505":
		return status.Error(codes.AlreadyExists, "vehicle already exists")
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
