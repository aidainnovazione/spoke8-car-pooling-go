package notificationclient

import (
	"car-pooling-go/internal/models"
	"car-pooling-go/pkg/notification-client/pb"
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/structpb"
)

type NotificationClient struct {
	config *NotificationConfig
	client pb.NotificationServiceClient
	conn   *grpc.ClientConn
}

func NewNotificationClient(cfg *NotificationConfig) (*NotificationClient, error) {
	address := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	conn, err := grpc.Dial(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(1024*1024*1024*5),
			grpc.MaxCallSendMsgSize(1024*1024*1024*5),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to notification service: %w", err)
	}

	client := pb.NewNotificationServiceClient(conn)

	return &NotificationClient{
		config: cfg,
		client: client,
		conn:   conn,
	}, nil
}

func (n *NotificationClient) SendPushToUser(ctx context.Context, notification models.Notification) (bool, error) {
	req := &pb.SendPushRequest{
		User:   notification.Recipient,
		Tenant: notification.Tenant,
		Title:  notification.Title,
		Body:   notification.Body,
	}

	if notification.Data != nil {
		s, err := structpb.NewStruct(notification.Data)
		if err != nil {
			return false, fmt.Errorf("failed to convert data map to protobuf struct: %w", err)
		}
		req.Data = s
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	res, err := n.client.SendPushToUser(ctx, req)
	if err != nil {
		return false, err
	}

	return res.Success, nil
}

func (n *NotificationClient) Close() error {
	return n.conn.Close()
}
