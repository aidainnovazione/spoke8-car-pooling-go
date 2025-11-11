package integration

import (
	"car-pooling-go/internal/config"
	"car-pooling-go/internal/controller"
	"car-pooling-go/internal/repository"
	"car-pooling-go/internal/service"
	"car-pooling-go/pkg/authz"
	"car-pooling-go/pkg/logger"
	notificationclient "car-pooling-go/pkg/notification-client"
	"car-pooling-go/test/integration/routines"
	"context"
	"fmt"
	"log"
	"os"
	"testing"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	HOST     = "localhost"
	PORT     = 5798
	USERNAME = "postgres"
	PASSWORD = "postgres"
	DBNAME   = "test"
	postgres *embeddedpostgres.EmbeddedPostgres

	// context
	ctxDriver           context.Context
	ctxPassenger        context.Context
	ctxPassenger2       context.Context
	ctxAttacker         context.Context
	ctxAnotherTenant    context.Context
	ctxNotAuthenticated context.Context

	// controllers
	Routines *routines.Routines
)

type ctxKey string

func TestMain(m *testing.M) {
	// Logger
	logr, err := logger.NewZapLogger(config.AppConfig.Log)
	if err != nil {
		log.Fatalf("failed to create logger: %v", err)
	}
	defer logr.Instance.Sync()

	// Embedded Postgres
	tmpDir := "./.postgres/data"
	postgres = embeddedpostgres.NewDatabase(
		embeddedpostgres.DefaultConfig().
			Port(uint32(PORT)).
			DataPath(tmpDir).
			Username(USERNAME).
			Password(PASSWORD).
			Database(DBNAME).
			Logger(nil), // Disable logs
	)
	defer os.RemoveAll(tmpDir)
	if err := postgres.Start(); err != nil {
		log.Fatalf("failed to start postgres: %v", err)
	}

	// Connection pool
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		USERNAME, PASSWORD, HOST, PORT, DBNAME)
	dbpool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatalf("unable to create connection pool: %v", err)
	}

	notificationClient, err := notificationclient.NewNotificationClient(&config.AppConfig.Notification)
	if err != nil {
		log.Fatalf("Failed to create notification client: %v", err)
	}

	// Migrate and initialize service
	repository.Migrate(dbpool, logr)
	queries := repository.New(dbpool)

	// init controllers
	vehicleService := service.NewVehicleService(queries, logr)
	vehicleController := controller.NewVehicleController(vehicleService, logr)

	tripService := service.NewTripService(queries, logr, notificationClient)
	bookService := service.NewBookService(queries, logr, notificationClient)

	bookController := controller.NewBookController(bookService, tripService, logr)
	tripController := controller.NewTripController(bookService, tripService, vehicleService, logr, notificationClient)

	gtfsService := service.NewGtfsTripService(queries, logr)

	Routines = &routines.Routines{
		VehicleController: vehicleController,
		TripController:    tripController,
		BookController:    bookController,
		GtfsService:       gtfsService,
	}

	// define mock contexts
	ctxDriver = context.WithValue(
		context.Background(),
		authz.UserCtxKey,
		authz.User{
			Username: "admin",
			Groups:   []string{},
			Owner:    "spoke8",
		},
	)
	ctxPassenger = context.WithValue(
		context.Background(),
		authz.UserCtxKey,
		authz.User{
			Username: "passenger",
			Groups:   []string{},
			Owner:    "spoke8",
		},
	)
	ctxPassenger2 = context.WithValue(
		context.Background(),
		authz.UserCtxKey,
		authz.User{
			Username: "passenger2",
			Groups:   []string{},
			Owner:    "spoke8",
		},
	)
	ctxAttacker = context.WithValue(
		context.Background(),
		authz.UserCtxKey,
		authz.User{
			Username: "attacker",
			Groups:   []string{},
			Owner:    "spoke8",
		},
	)
	ctxAnotherTenant = context.WithValue(
		context.Background(),
		authz.UserCtxKey,
		authz.User{
			Username: "attacker",
			Groups:   []string{},
			Owner:    "extraneous",
		},
	)
	ctxNotAuthenticated = context.Background()

	// Run tests
	m.Run()

	// Cleanup
	dbpool.Close()
	postgres.Stop()
	os.RemoveAll("./.postgres")
}
