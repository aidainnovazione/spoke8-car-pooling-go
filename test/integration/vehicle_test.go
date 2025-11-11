package integration

import (
	"car-pooling-go/internal/pb"
	"encoding/json"
	"testing"
)

func TestVehicleControllerIntegration(t *testing.T) {

	var vehicle *pb.Vehicle

	// no preconfigure
	// start test story
	t.Run("create vehicle (wrong: user not authenticated)", func(t *testing.T) {
		vehicleResp, err := Routines.VehicleController.AddUserVehicle(ctxNotAuthenticated, &pb.AddVehicleRequest{
			Make:         "Toyota",
			Model:        "Camry",
			Year:         2020,
			Color:        "Blue",
			LicensePlate: "ABC123",
			Type:         "CAR",
			Seats:        5,
			FuelType:     "PETROL",
			Ac:           true,
			Photo:        "",
		})
		if vehicleResp != nil {
			t.Fatalf("expected vehicle response to be nil, got %+v", vehicleResp)
		}
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected error 'rpc error: code = Unauthenticated desc = user not authenticated' but got: %v", err.Error())
		}
	})

	t.Run("create vehicle (wrong: missing make)", func(t *testing.T) {
		_, err := Routines.VehicleController.AddUserVehicle(ctxDriver, &pb.AddVehicleRequest{})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = vehicle field 'make' is missing" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = vehicle field 'make' is missing' but got: %v", err.Error())
		}
	})

	t.Run("create vehicle (wrong: missing model)", func(t *testing.T) {
		_, err := Routines.VehicleController.AddUserVehicle(ctxDriver, &pb.AddVehicleRequest{
			Make: "Toyota",
		})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = vehicle field 'model' is missing" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = vehicle field 'model' is missing' but got: %v", err.Error())
		}
	})

	t.Run("create vehicle (wrong: missing field 'licensePlate')", func(t *testing.T) {

		_, err := Routines.VehicleController.AddUserVehicle(ctxDriver, &pb.AddVehicleRequest{
			Make:  "Toyota",
			Model: "Camry",
		})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = vehicle field 'licensePlate' is missing" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = vehicle field 'licensePlate' is missing' but got: %v", err.Error())
		}
	})

	t.Run("create vehicle (wrong: invalid type)", func(t *testing.T) {
		_, err := Routines.VehicleController.AddUserVehicle(ctxDriver, &pb.AddVehicleRequest{
			LicensePlate: "TEST123",
			Type:         "INVALID_TYPE",
			Make:         "Toyota",
			Model:        "Camry",
			FuelType:     "PETROL",
		})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = vehicle field 'type' is invalid (allowed values: [CAR VAN SUV])" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = vehicle field 'type' is invalid (allowed values: [CAR VAN SUV])' but got: %v", err.Error())
		}
	})

	t.Run("create vehicle (wrong: invalid fuel type)", func(t *testing.T) {
		_, err := Routines.VehicleController.AddUserVehicle(ctxDriver, &pb.AddVehicleRequest{
			LicensePlate: "TEST123",
			FuelType:     "INVALID_FUEL",
			Make:         "Toyota",
			Model:        "Camry",
			Type:         "VAN",
		})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = vehicle field 'fuelType' is invalid (allowed values: [PETROL DIESEL ELECTRIC HYBRID LPG])" {
			t.Errorf("expected 'rpc error: code = InvalidArgument desc = vehicle field 'fuelType' is invalid (allowed values: [PETROL DIESEL ELECTRIC HYBRID LPG])' but got: %v", err.Error())
		}
	})

	t.Run("create vehicle (right)", func(t *testing.T) {
		vehicleResp, err := Routines.VehicleController.AddUserVehicle(ctxDriver, &pb.AddVehicleRequest{
			Make:         "Toyota",
			Model:        "Camry",
			Year:         2020,
			Color:        "Blue",
			LicensePlate: "ABC125",
			Type:         "CAR",
			Seats:        5,
			FuelType:     "PETROL",
			Ac:           true,
			Photo:        "",
		})

		if err != nil {
			t.Fatalf("failed to create vehicle: %v", err)
		}

		// Assertions
		expected := pb.Vehicle{
			Make:         "Toyota",
			Model:        "Camry",
			Year:         2020,
			Color:        "Blue",
			LicensePlate: "ABC125",
			Type:         "CAR",
			Seats:        5,
			FuelType:     "PETROL",
			Ac:           true,
			Photo:        "",
		}

		if vehicleResp.Vehicle.Id == "" {
			t.Error("vehicle ID is empty")
		}

		expected.Id = vehicleResp.Vehicle.Id
		expected.CreatedAt = vehicleResp.Vehicle.CreatedAt
		expected.UpdatedAt = vehicleResp.Vehicle.UpdatedAt

		expectedJSON, err1 := json.Marshal(expected)
		gotJSON, err2 := json.Marshal(vehicleResp.Vehicle)
		if err1 != nil || err2 != nil {
			t.Fatalf("failed to marshal vehicles: %v %v", err1, err2)
		}
		if string(expectedJSON) != string(gotJSON) {
			t.Errorf("vehicle mismatch (-expected +got):\nexpected: %s\ngot: %s", expectedJSON, gotJSON)
		}

		vehicle = vehicleResp.Vehicle
	})

	t.Run("create vehicle (right: duplicate licensePlate)", func(t *testing.T) {
		_, err := Routines.VehicleController.AddUserVehicle(ctxPassenger, &pb.AddVehicleRequest{
			Make:         "Toyota",
			Model:        "Camry",
			Year:         2020,
			Color:        "Blue",
			LicensePlate: "ABC125",
			Type:         "CAR",
			Seats:        5,
			FuelType:     "PETROL",
			Ac:           true,
			Photo:        "",
		})

		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
	})

	t.Run("get vehicle (wrong: user not authenticated)", func(t *testing.T) {
		_, err := Routines.VehicleController.GetUserVehicle(ctxNotAuthenticated, &pb.GetVehicleRequest{Id: vehicle.Id})
		if err == nil {
			t.Errorf("expected error but got none")
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected 'rpc error: code = Unauthenticated desc = user not authenticated' but got: %v", err.Error())
		}
	})

	t.Run("get vehicle (wrong: vehicle not found)", func(t *testing.T) {
		got, err := Routines.VehicleController.GetUserVehicle(ctxDriver, &pb.GetVehicleRequest{Id: "nonexistent"})
		if err == nil {
			t.Errorf("expected error but got none")
		}
		if got != nil {
			t.Errorf("expected no data but got: %v", got.Vehicle)
		}
		if err.Error() != "rpc error: code = NotFound desc = vehicle not found" {
			t.Errorf("expected 'rpc error: code = NotFound desc = vehicle not found' but got: %v", err.Error())
		}
	})

	t.Run("get vehicle (right)", func(t *testing.T) {
		got, err := Routines.VehicleController.GetUserVehicle(ctxDriver, &pb.GetVehicleRequest{Id: vehicle.Id})
		if err != nil {
			t.Errorf("expected no error but got: %v", err)
		}
		if got.Vehicle == nil {
			t.Errorf("expected vehicle but got none")
		}
		if got.Message != "vehicle retrieved successfully" {
			t.Errorf("expected 'vehicle retrieved successfully' but got: %v", got.Message)
		}
	})

	t.Run("get user vehicles (right: no data)", func(t *testing.T) {
		got, err := Routines.VehicleController.GetUserVehicles(ctxAttacker, &pb.GetVehiclesRequest{})
		if err != nil {
			t.Errorf("expected no error but got: %v", err)
		}
		if len(got.Vehicles) != 0 {
			t.Errorf("expected no vehicles but got: %v", got.Vehicles)
		}
	})

	t.Run("get user vehicles (wrong: not authenticated)", func(t *testing.T) {
		got, err := Routines.VehicleController.GetUserVehicles(ctxNotAuthenticated, &pb.GetVehiclesRequest{})
		if err == nil {
			t.Errorf("expected no error but got: %v", err)
		}
		if got != nil {
			t.Errorf("expected no data but got: %v", got.Vehicles)
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected 'rpc error: code = Unauthenticated desc = user not authenticated' but got: %v", err.Error())
		}
	})

	t.Run("get user vehicles (right)", func(t *testing.T) {
		got, err := Routines.VehicleController.GetUserVehicles(ctxDriver, &pb.GetVehiclesRequest{})
		if err != nil {
			t.Errorf("expected no error but got: %v", err)
		}
		if got.Vehicles == nil {
			t.Errorf("expected vehicle but got none")
		}
		if got.Message != "vehicles retrieved successfully" {
			t.Errorf("expected 'vehicles retrieved successfully' but got: %v", got.Message)
		}
	})

	t.Run("update vehicle (wrong: user not authenticated)", func(t *testing.T) {
		make := "Opel"
		model := "Corsa"
		year := int32(2021)
		color := "Red"
		licensePlate := "AYZ123"
		vehicleType := "VAN"
		seats := int32(4)
		fuelType := "DIESEL"
		ac := false
		photo := ""

		editedVehicle, err := Routines.VehicleController.UpdateUserVehicle(ctxNotAuthenticated, &pb.UpdateVehicleRequest{

			Id:           vehicle.Id,
			Make:         &make,
			Model:        &model,
			Year:         &year,
			Color:        &color,
			LicensePlate: &licensePlate,
			Type:         &vehicleType,
			Seats:        &seats,
			FuelType:     &fuelType,
			Ac:           &ac,
			Photo:        &photo,
		})
		if editedVehicle != nil {
			t.Fatalf("expected edited vehicle to be nil, got %+v", editedVehicle)
		}
		if err == nil {
			t.Fatalf("failed to update vehicle: %v", err)
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected error 'rpc error: code = Unauthenticated desc = user not authenticated' but got: %v", err.Error())
		}
	})

	t.Run("update vehicle (wrong: vehicle not found)", func(t *testing.T) {
		make := "Opel"
		model := "Corsa"
		year := int32(2021)
		color := "Red"
		licensePlate := "AYZ123"
		vehicleType := "VAN"
		seats := int32(4)
		fuelType := "DIESEL"
		ac := false
		photo := ""

		editedVehicle, err := Routines.VehicleController.UpdateUserVehicle(ctxDriver, &pb.UpdateVehicleRequest{

			Id:           "fake-id",
			Make:         &make,
			Model:        &model,
			Year:         &year,
			Color:        &color,
			LicensePlate: &licensePlate,
			Type:         &vehicleType,
			Seats:        &seats,
			FuelType:     &fuelType,
			Ac:           &ac,
			Photo:        &photo,
		})
		if editedVehicle != nil {
			t.Fatalf("expected edited vehicle to be nil, got %+v", editedVehicle)
		}
		if err == nil {
			t.Fatalf("failed to update vehicle: %v", err)
		}
		if err.Error() != "rpc error: code = NotFound desc = vehicle not found" {
			t.Errorf("expected 'rpc error: code = NotFound desc = vehicle not found' error, got %v", err)
		}
	})

	t.Run("update vehicle (wrong: user not owner)", func(t *testing.T) {
		make := "Opel"
		model := "Corsa"
		year := int32(2021)
		color := "Red"
		licensePlate := "AYZ123"
		vehicleType := "VAN"
		seats := int32(4)
		fuelType := "DIESEL"
		ac := false
		photo := ""

		editedVehicle, err := Routines.VehicleController.UpdateUserVehicle(ctxAttacker, &pb.UpdateVehicleRequest{

			Id:           vehicle.Id,
			Make:         &make,
			Model:        &model,
			Year:         &year,
			Color:        &color,
			LicensePlate: &licensePlate,
			Type:         &vehicleType,
			Seats:        &seats,
			FuelType:     &fuelType,
			Ac:           &ac,
			Photo:        &photo,
		})
		if editedVehicle != nil {
			t.Fatalf("expected edited vehicle to be nil, got %+v", editedVehicle)
		}
		if err == nil {
			t.Fatalf("failed to update vehicle: %v", err)
		}
		if err.Error() != "rpc error: code = NotFound desc = vehicle not found" {
			t.Errorf("expected 'rpc error: code = NotFound desc = vehicle not found' error, got %v", err)
		}
	})

	t.Run("update vehicle (right: partial update)", func(t *testing.T) {
		color := "Green"
		editedVehicle, err := Routines.VehicleController.UpdateUserVehicle(ctxDriver, &pb.UpdateVehicleRequest{

			Id:    vehicle.Id,
			Color: &color,
			// Other fields nil

		})
		// Should only update color, preserve other fields
		if err != nil {
			t.Fatalf("failed to update vehicle: %v", err)
		}
		if editedVehicle == nil {
			t.Fatalf("expected edited vehicle to be non-nil")
		}
	})

	t.Run("update vehicle (wrong: invalid fuel type)", func(t *testing.T) {
		licensePlate := "TEST123"
		vehicleType := "CAR"
		make := "Toyota"
		model := "Camry"
		fuelType := "INVALID_FUEL"

		_, err := Routines.VehicleController.UpdateUserVehicle(ctxDriver, &pb.UpdateVehicleRequest{

			Id:           vehicle.Id,
			LicensePlate: &licensePlate,
			Type:         &vehicleType,
			Make:         &make,
			Model:        &model,
			FuelType:     &fuelType,
		})
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = vehicle field 'fuelType' is invalid (allowed values: [PETROL DIESEL ELECTRIC HYBRID LPG])" {
			t.Errorf("expected error 'rpc error: code = InvalidArgument desc = vehicle field 'fuelType' is invalid (allowed values: [PETROL DIESEL ELECTRIC HYBRID LPG])' but got: %v", err.Error())
		}
	})

	t.Run("update vehicle (wrong: invalid type)", func(t *testing.T) {
		licensePlate := "TEST123"
		vehicleType := "INVALID_TYPE"
		make := "Toyota"
		model := "Camry"
		fuelType := "PETROL"

		_, err := Routines.VehicleController.UpdateUserVehicle(ctxDriver, &pb.UpdateVehicleRequest{

			Id:           vehicle.Id,
			LicensePlate: &licensePlate,
			Type:         &vehicleType,
			Make:         &make,
			Model:        &model,
			FuelType:     &fuelType,
		})
		// Should only update color, preserve other fields
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = InvalidArgument desc = vehicle field 'type' is invalid (allowed values: [CAR VAN SUV])" {
			t.Errorf("expected error 'rpc error: code = InvalidArgument desc = vehicle field 'type' is invalid (allowed values: [CAR VAN SUV])' but got: %v", err.Error())
		}
	})

	t.Run("update vehicle (right)", func(t *testing.T) {
		make := "Opel"
		model := "Corsa"
		year := int32(2021)
		color := "Red"
		licensePlate := "AYZ123"
		vehicleType := "VAN"
		seats := int32(4)
		fuelType := "DIESEL"
		ac := false
		photo := ""

		editedVehicle, err := Routines.VehicleController.UpdateUserVehicle(ctxDriver, &pb.UpdateVehicleRequest{

			Id:           vehicle.Id,
			Make:         &make,
			Model:        &model,
			Year:         &year,
			Color:        &color,
			LicensePlate: &licensePlate,
			Type:         &vehicleType,
			Seats:        &seats,
			FuelType:     &fuelType,
			Ac:           &ac,
			Photo:        &photo,
		})
		if err != nil {
			t.Fatalf("failed to update vehicle: %v", err)
		}

		expected := pb.Vehicle{
			Id:           vehicle.Id,
			Make:         "Opel",
			Model:        "Corsa",
			Year:         2021,
			Color:        "Red",
			LicensePlate: "AYZ123",
			Type:         "VAN",
			Seats:        4,
			FuelType:     "DIESEL",
			Ac:           false,
			Photo:        "",
			UpdatedAt:    editedVehicle.Vehicle.UpdatedAt,
			CreatedAt:    editedVehicle.Vehicle.CreatedAt,
		}
		expectedJSON, err1 := json.Marshal(expected)
		gotJSON, err2 := json.Marshal(editedVehicle.Vehicle)
		if err1 != nil || err2 != nil {
			t.Fatalf("failed to marshal vehicles: %v %v", err1, err2)
		}
		if string(expectedJSON) != string(gotJSON) {
			t.Errorf("vehicle mismatch (-expected +got):\nexpected: %s\ngot: %s", expectedJSON, gotJSON)
		}
		vehicle = editedVehicle.Vehicle
	})

	t.Run("delete vehicle (wrong: user not authenticated)", func(t *testing.T) {
		deletedVehicleRes, err := Routines.VehicleController.DeleteUserVehicle(ctxNotAuthenticated, &pb.DeleteVehicleRequest{
			Id: vehicle.Id,
		})
		if deletedVehicleRes != nil {
			t.Fatalf("expected deleted vehicle to be nil, got %+v", deletedVehicleRes)
		}
		if err == nil {
			t.Fatalf("failed to update vehicle: %v", err)
		}
		if err.Error() != "rpc error: code = Unauthenticated desc = user not authenticated" {
			t.Errorf("expected error 'rpc error: code = Unauthenticated desc = user not authenticated' but got: %v", err.Error())
		}
	})

	t.Run("delete vehicle (wrong: vehicle not found)", func(t *testing.T) {
		deletedVehicleRes, err := Routines.VehicleController.DeleteUserVehicle(ctxDriver, &pb.DeleteVehicleRequest{
			Id: "fake-id",
		})
		if deletedVehicleRes != nil {
			t.Errorf("expected deleted vehicle to be nil, got %+v", deletedVehicleRes)
		}
		if err == nil {
			t.Fatalf("expected error but got none")
		}
		if err.Error() != "rpc error: code = NotFound desc = vehicle not found" {
			t.Errorf("expected 'rpc error: code = NotFound desc = vehicle not found' error, got %v", err)
		}
	})

	t.Run("delete vehicle (right)", func(t *testing.T) {
		deletedVehicleRes, err := Routines.VehicleController.DeleteUserVehicle(ctxDriver, &pb.DeleteVehicleRequest{
			Id: vehicle.Id,
		})
		if err != nil {
			t.Fatalf("failed to delete vehicle: %v", err)
		}
		if deletedVehicleRes.VehicleId != vehicle.Id {
			t.Errorf("expected deleted vehicle ID to be %s, got %s",
				vehicle.Id, deletedVehicleRes.VehicleId)
		}
	})
}
