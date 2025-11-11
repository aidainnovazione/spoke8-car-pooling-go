package config

import (
	"car-pooling-go/pkg/logger"
	notificationclient "car-pooling-go/pkg/notification-client"
)

var AppConfig Configuration

type Configuration struct {
	Service            ServiceConfig                         `toml:"service" yaml:"service"`
	Log                logger.LoggerConfig                   `toml:"log" yaml:"log"`
	Database           DatabaseConfig                        `toml:"database" yaml:"database"`
	GrpcStorageService ServiceConfig                         `toml:"service" yaml:"grpcStorageService"`
	Authentication     AuthenticationConfig                  `toml:"authentication" yaml:"authentication"`
	Notification       notificationclient.NotificationConfig `toml:"notification" yaml:"notification""`
}

func (c *Configuration) Validate() error {
	if err := c.Service.Validate(); err != nil {
		return err
	}

	if err := c.Log.Validate(); err != nil {
		return err
	}

	// if err := c.Database.Validate(); err != nil {
	// 	return err
	// }

	if err := c.Authentication.Validate(); err != nil {
		return err
	}

	if err := c.Notification.Validate(); err != nil {
		return err
	}

	return nil
}
