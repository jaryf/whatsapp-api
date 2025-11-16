package config

import "errors"

// Config 包含 WhatsApp Cloud API 配置
type Config struct {
	BaseURL       string
	APIVersion    string
	AccessToken   string
	PhoneNumberID string
	Debug         bool
}

// Default 返回默认配置
func Default() *Config {
	return &Config{
		BaseURL:    "https://graph.facebook.com",
		APIVersion: "v18.0",
	}
}

// Validate 验证配置
func (c *Config) Validate() error {
	if c.AccessToken == "" {
		return errors.New("access token is required")
	}
	if c.PhoneNumberID == "" {
		return errors.New("phone number ID is required")
	}
	return nil
}
