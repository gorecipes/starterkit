package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all application configuration values
type Config struct {
	Port          int    `mapstructure:"port"`
	Host          string `mapstructure:"host"`
	Debug         bool   `mapstructure:"debug"`
	EnableLogging bool   `mapstructure:"enable_logging"`

	// Database configuration
	DatabaseURL      string `mapstructure:"database_url"`
	DatabasePoolSize int    `mapstructure:"database_pool_size"`

	// API configuration
	APITimeout   int `mapstructure:"api_timeout"`
	APIRateLimit int `mapstructure:"api_rate_limit"`

	// Shutdown configuration
	ShutdownTimeout int `mapstructure:"shutdown_timeout"`
}

// LoadConfig loads configuration from .env file and environment variables.
// Environment variables (set via system) take precedence over .env file values.
// If .env file doesn't exist, only system environment variables are used.
func LoadConfig() (*Config, error) {
	v := viper.New()

	// Set default values
	setDefaults(v)

	// Configure to read from .env file
	v.SetConfigFile(".env")
	v.SetConfigType("env")

	// Enable automatic environment variable reading
	// Env vars will override .env file values
	v.AutomaticEnv()

	// Replace dots and underscores in env var names to match struct tags
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Try to read .env file (ignore error if file doesn't exist)
	if err := v.ReadInConfig(); err != nil {
		// .env file not found - this is okay, we'll use env vars and defaults
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Printf("Warning: error reading .env file: %v", err)
		}
	} else {
		log.Println("Loaded .env file (system env vars will override .env values)")
	}

	// Unmarshal config into struct
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate configuration
	if err := validateConfig(&cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// setDefaults sets default values for configuration
func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("port", 8880)
	v.SetDefault("host", "localhost")
	v.SetDefault("debug", false)
	v.SetDefault("enable_logging", true)

	// Database defaults
	v.SetDefault("database_pool_size", 10)

	// API defaults
	v.SetDefault("api_timeout", 30)
	v.SetDefault("api_rate_limit", 100)

	// Shutdown defaults
	v.SetDefault("shutdown_timeout", 10)
}

// validateConfig performs basic validation of configuration values
func validateConfig(cfg *Config) error {
	if cfg.Port < 1 || cfg.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got %d", cfg.Port)
	}

	if cfg.Host == "" {
		return fmt.Errorf("host cannot be empty")
	}

	if cfg.DatabasePoolSize < 1 {
		return fmt.Errorf("database_pool_size must be at least 1, got %d", cfg.DatabasePoolSize)
	}

	if cfg.APITimeout < 0 {
		return fmt.Errorf("api_timeout cannot be negative, got %d", cfg.APITimeout)
	}

	if cfg.APIRateLimit < 0 {
		return fmt.Errorf("api_rate_limit cannot be negative, got %d", cfg.APIRateLimit)
	}

	if cfg.ShutdownTimeout < 0 {
		return fmt.Errorf("shutdown_timeout cannot be negative, got %d", cfg.ShutdownTimeout)
	}

	return nil
}
