package notificationclient

import "fmt"

type NotificationConfig struct {
	Host string `toml:"host" yaml:"host"`
	Port int    `toml:"port" yaml:"port"`
}

func (n *NotificationConfig) Validate() error {
	if n.Host == "" {
		return fmt.Errorf("notification service host is required")
	}
	if n.Port <= 0 || n.Port > 65535 {
		return fmt.Errorf("notification service port must be between 1 and 65535")
	}
	return nil
}
