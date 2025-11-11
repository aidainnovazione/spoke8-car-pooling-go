package service

import (
	"context"
	"time"

	"car-pooling-go/internal/models"
	"car-pooling-go/internal/repository"
	"car-pooling-go/pkg/logger"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"

	gtfsrt "github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
)

type GtfsTripService struct {
	repo *repository.Queries
	lc   logger.Logger
}

func NewGtfsTripService(repo *repository.Queries, lc logger.Logger) *GtfsTripService {
	return &GtfsTripService{repo: repo, lc: lc}
}

func (s *GtfsTripService) GtfsTripUpdate(ctx context.Context, tenant string) ([]byte, error) {

	s.lc.Debug("preparing GTFS trip update for tenant", tenant)

	tripDaos, err := s.repo.GetTenantTripsWithVehicle(ctx, tenant)
	if err != nil {
		s.lc.Errorf("failed to get trips for GTFS update", "error", err)
		return nil, status.Error(codes.Internal, "failed to get trips for GTFS update")
	}
	s.lc.Debugf("fetched trips for tenant", tenant, "numTrips", len(tripDaos))

	trips := make([]models.Trip, len(tripDaos))
	for i, tripDao := range tripDaos {
		tripDao := repository.TripByTenantDAO{
			Single: tripDao,
		}
		trips[i] = tripDao.ToModel()
	}

	feed, err := s.createGtfsRTFeedFromTrips(trips)
	if err != nil {
		s.lc.Errorf("failed to create GTFS feed from trips", "error", err)
		return nil, status.Error(codes.Internal, "failed to get GTFS feed")
	}

	s.lc.Debugf("GTFS feed for tenant", tenant, "feedSize", len(feed))

	return feed, nil
}

func (s *GtfsTripService) createGtfsRTFeedFromTrips(trips []models.Trip) ([]byte, error) {
	feed := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{
			GtfsRealtimeVersion: proto.String("2.0"),
			Incrementality:      gtfsrt.FeedHeader_FULL_DATASET.Enum(),
			Timestamp:           proto.Uint64(uint64(time.Now().Unix())),
		},
	}

	for i := range trips {
		entity, err := s.convertTripToGtfsEntity(trips[i])
		if err != nil {
			s.lc.Errorf("failed to convert trip to GTFS entity", "error", err)
			return nil, err
		}
		feed.Entity = append(feed.Entity, entity)
	}
	s.lc.Debugf("created GTFS feed with number of entities", len(feed.Entity))

	return proto.Marshal(feed)
}

func (s *GtfsTripService) convertTripToGtfsEntity(trip models.Trip) (*gtfsrt.FeedEntity, error) {

	entity := &gtfsrt.FeedEntity{
		Id: proto.String(trip.Id),
		TripUpdate: &gtfsrt.TripUpdate{

			// trip info
			Trip: &gtfsrt.TripDescriptor{
				TripId:    proto.String(trip.Id),
				StartDate: proto.String(trip.DepartureDate.Format("2006-01-02")),
				StartTime: proto.String(trip.DepartureDate.Format("15:04:05")),

				// TODO: use real data
				RouteId: proto.String(""),
				// action
				ScheduleRelationship: gtfsrt.TripDescriptor_ADDED.Enum(),
			},

			// trip properties
			TripProperties: &gtfsrt.TripUpdate_TripProperties{
				StartDate: proto.String(trip.DepartureDate.Format("2006-01-02")),
				StartTime: proto.String(trip.DepartureDate.Format("15:04:05")),
			},

			// trip vehicle information
			Vehicle: &gtfsrt.VehicleDescriptor{
				Id:           proto.String(trip.Vehicle.Id),
				Label:        proto.String(trip.Vehicle.Model),
				LicensePlate: proto.String(trip.Vehicle.LicensePlate),
			},

			StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{},
		},
	}

	for i, stop := range trip.IntermediateStops {
		// Set random timestamp for Arrival and Departure
		// Set arrival time to 2025-08-04 13:00:00 UTC

		entity.TripUpdate.StopTimeUpdate = append(entity.TripUpdate.StopTimeUpdate, &gtfsrt.TripUpdate_StopTimeUpdate{
			// StopId: proto.String(s.StopId),
			Arrival: &gtfsrt.TripUpdate_StopTimeEvent{
				Time:  proto.Int64(stop.ArrivalDateTime.Unix()),
				Delay: proto.Int32(int32(stop.ArrivalDelay)),
			},
			Departure: &gtfsrt.TripUpdate_StopTimeEvent{
				Time:  proto.Int64(stop.DepartureDate.Unix()),
				Delay: proto.Int32(int32(stop.DepartureDelay)),
			},

			StopSequence: proto.Uint32(uint32(i + 1)),
		})
	}
	return entity, nil
}
