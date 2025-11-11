package config

import "fmt"

type AuthenticationConfig struct {
	Enabled       bool     `toml:"enabled" yaml:"enabled"`
	JwksUrl       string   `toml:"jwksUrl" yaml:"jwksUrl"`
	UsernameClaim string   `toml:"usernameClaim" yaml:"usernameClaim"`
	TenantClaim   string   `toml:"tenantClaim" yaml:"tenantClaim"`
	RolesClaim    string   `toml:"rolesClaim" yaml:"rolesClaim"`
	SkipUrls      []string `toml:"skipUrls" yaml:"skipUrls"`
}

func (c *AuthenticationConfig) Validate() error {
	if c.JwksUrl == "" {
		return fmt.Errorf("Authentication.JwksUrl is required")
	}
	if c.UsernameClaim == "" {
		return fmt.Errorf("Authentication.UsernameClaim is required")
	}
	if c.TenantClaim == "" {
		return fmt.Errorf("Authentication.TenantClaim is required")
	}
	if c.RolesClaim == "" {
		return fmt.Errorf("Authentication.RolesClaim is required")
	}
	return nil
}
