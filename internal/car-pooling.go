package internal

import (
	"car-pooling-go/internal/config"
	"car-pooling-go/internal/controller"
	"car-pooling-go/internal/pb"
	"car-pooling-go/internal/repository"
	"car-pooling-go/internal/service"
	"car-pooling-go/pkg/authz"
	"car-pooling-go/pkg/logger"
	notificationclient "car-pooling-go/pkg/notification-client"
	"context"
	"fmt"
	"net"
	"net/http"

	"sync"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

var once sync.Once

type CarPoolingManager struct {
	version  string
	logger   logger.Logger
	e        *echo.Echo
	grpcConn *grpc.ClientConn

	// services
	gtfsService *service.GtfsTripService

	// controllers
	tripController    *controller.TripController
	vehicleController *controller.VehicleController
	bookController    *controller.BookController

	notificationClient *notificationclient.NotificationClient
}

func Main(version string, e *echo.Echo, logger logger.Logger, repo *repository.Queries, notificationClient *notificationclient.NotificationClient) *CarPoolingManager {
	// initialize the echo instance
	vehicleService := service.NewVehicleService(repo, logger)
	vehicleController := controller.NewVehicleController(vehicleService, logger)

	tripService := service.NewTripService(repo, logger, notificationClient)
	bookService := service.NewBookService(repo, logger, notificationClient)

	bookController := controller.NewBookController(bookService, tripService, logger)
	tripController := controller.NewTripController(bookService, tripService, vehicleService, logger, notificationClient)

	gtfsTripService := service.NewGtfsTripService(repo, logger)

	return &CarPoolingManager{
		version: version,
		logger:  logger,
		e:       e,

		// services
		gtfsService: gtfsTripService,

		// controller
		tripController:    tripController,
		vehicleController: vehicleController,
		bookController:    bookController,
	}
}

func (pm *CarPoolingManager) Start() error {

	err := pm.startGrpc()
	if err != nil {
		return err
	}

	err = pm.connectToGrpcServer()
	if err != nil {
		return err
	}

	// Load echo middlewares
	pm.loadMiddlewares()

	// Load routes
	pm.LoadRoutes()

	host := config.AppConfig.Service.Host
	port := config.AppConfig.Service.Port
	pm.logger.Infof("Starting server on %s:%d", host, port)
	return pm.e.Start(fmt.Sprintf("%s:%d", host, port))
}

func (pm *CarPoolingManager) startGrpc() error {
	once.Do(func() {
		grpcPort := config.AppConfig.Service.GrpcPort
		address := fmt.Sprintf("%s:%d", config.AppConfig.Service.Host, grpcPort)
		pm.logger.Infof("Starting gRPC server on %d", grpcPort)

		grpcServer := grpc.NewServer(
			grpc.MaxRecvMsgSize(1024*1024*1024*5), // 5 GB max
			grpc.MaxSendMsgSize(1024*1024*1024*5),
			grpc.UnaryInterceptor(authz.JWTAuthInterceptor(config.AppConfig.Authentication.SkipUrls, authz.JWTAuthInterceptorConfig{
				JwksUrl:       config.AppConfig.Authentication.JwksUrl,
				UsernameClaim: config.AppConfig.Authentication.UsernameClaim,
				TenantClaim:   config.AppConfig.Authentication.TenantClaim,
				RolesClaim:    config.AppConfig.Authentication.RolesClaim,
			}, pm.logger)),
		)

		go func() {
			lis, err := net.Listen("tcp", address)
			if err != nil {
				return
			}

			// Register reflection service on gRPC server.
			reflection.Register(grpcServer)

			// register grpc services
			pb.RegisterTripServiceServer(grpcServer, pm.tripController)
			pb.RegisterVehicleServiceServer(grpcServer, pm.vehicleController)
			pb.RegisterBookServiceServer(grpcServer, pm.bookController)

			// Serve gRPC server
			grpcServer.Serve(lis)
		}()
	})

	return nil
}

// connectToGrpcServer connects to the gRPC server.
func (s *CarPoolingManager) connectToGrpcServer() error {

	url := fmt.Sprintf("%s:%d", config.AppConfig.Service.Host, config.AppConfig.Service.GrpcPort)
	conn, err := grpc.NewClient(url, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithDefaultCallOptions(
		grpc.MaxCallRecvMsgSize(1024*1024*1024*5), // 5 GB
		grpc.MaxCallSendMsgSize(1024*1024*1024*5),
	))
	if err != nil {

		return err
	}
	s.grpcConn = conn

	return nil
}

func (s *CarPoolingManager) loadMiddlewares() {
	s.e.HideBanner = true
	s.e.Use(
		// middleware.CORS(),
		middleware.Recover(),
	)
}

func (s *CarPoolingManager) LoadRoutes() error {

	// Serve Swagger UI at /swagger
	s.e.GET("/swagger/*", echoSwagger.EchoWrapHandler(
		echoSwagger.DocExpansion("none"),
		echoSwagger.URL("/swagger/doc.json"), // Directly point to your endpoint
	))

	// Serve the OpenAPI file
	s.e.GET("/swagger/doc.json", func(c echo.Context) error {
		return c.File("assets/swagger/metadata.swagger.json")
	})

	gwmux := runtime.NewServeMux(
		runtime.WithMetadata(func(ctx context.Context, r *http.Request) metadata.MD {
			md := make(map[string]string)
			if method, ok := runtime.RPCMethod(ctx); ok {
				md["method"] = method
			}
			if pattern, ok := runtime.HTTPPathPattern(ctx); ok {
				md["path"] = pattern
			}
			return metadata.New(md)
		}),
	)

	// Register gRPC services with the gateway
	err := pb.RegisterTripServiceHandler(context.Background(), gwmux, s.grpcConn)
	if err != nil {
		return fmt.Errorf("failed to register gRPC trip service: %w", err)
	}
	err = pb.RegisterVehicleServiceHandler(context.Background(), gwmux, s.grpcConn)
	if err != nil {
		return fmt.Errorf("failed to register gRPC vehicle service: %w", err)
	}
	err = pb.RegisterBookServiceHandler(context.Background(), gwmux, s.grpcConn)
	if err != nil {
		return fmt.Errorf("failed to register gRPC book service: %w", err)
	}

	s.e.GET("/api/v1/gtfs/:tenant", func(c echo.Context) error {
		feed, err := s.gtfsService.GtfsTripUpdate(c.Request().Context(), c.Param("tenant"))
		if err != nil {
			return err
		}
		return c.Blob(http.StatusOK, "application/x-protobuf", feed)
	})
	s.e.Any("/*", echo.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gwmux.ServeHTTP(w, r)
	})))

	return nil
}
