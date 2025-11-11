package main

import (
	"car-pooling-go/internal"
	"car-pooling-go/internal/config"
	"car-pooling-go/internal/repository"
	"car-pooling-go/pkg/configloader"
	"car-pooling-go/pkg/logger"
	notificationclient "car-pooling-go/pkg/notification-client"
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// Version is the version of the application
// This value is set at build time using ldflags
var Version = "0.0.0"

var (
	defaultConfigPath = "res/configuration.yaml"
	defaultPort       = 8080
)

func init() {
	configLoader := configloader.NewConfigLoader(defaultConfigPath, defaultPort)

	err := configLoader.ParseFlags()
	if err != nil {
		log.Fatalf("Parse flags failed. Error:%v\n", err)
	}

	// get the global configuration instance

	err = configLoader.LoadConfig(&config.AppConfig)
	if err != nil {
		log.Fatalf("Load config failed. Error:%v\n", err)
	}

}

func main() {
	logger, err := logger.NewZapLogger(config.AppConfig.Log)
	if err != nil {
		log.Fatalf("Create logger failed. Error:%v\n", err)
	}
	defer logger.Instance.Sync()

	dbpool, err := pgxpool.New(context.Background(), config.AppConfig.Database.ConnectionString())
	if err != nil {
		logger.Fatalf("Unable to create connection pool: %v\n", err)
	}
	defer dbpool.Close()
	logger.Infof("Connected to database %s successfully", config.AppConfig.Database.Database)

	repository.Migrate(dbpool, logger)
	queries := repository.New(dbpool)

	e := echo.New()

	notificationClient, err := notificationclient.NewNotificationClient(&config.AppConfig.Notification)
	if err != nil {
		logger.Fatalf("Failed to create notification client: %v", err)
	}

	carPoolingManager := internal.Main(Version, e, logger, queries, notificationClient)
	err = carPoolingManager.Start()
	if err != nil {
		logger.Fatalf("Start PoiManager failed: %w", err)
	}
}
