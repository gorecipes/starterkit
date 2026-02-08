package main

import (
	"os"
	"testing"

	"github.com/spf13/viper"
)

func TestSetDefaults(t *testing.T) {
	v := viper.New()
	setDefaults(v)

	tests := []struct {
		key      string
		expected interface{}
	}{
		{"port", 8880},
		{"host", "localhost"},
		{"debug", false},
		{"enable_logging", true},
		{"database_pool_size", 10},
		{"api_timeout", 30},
		{"api_rate_limit", 100},
		{"shutdown_timeout", 10},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			if got := v.Get(tt.key); got != tt.expected {
				t.Errorf("setDefaults() %s = %v, want %v", tt.key, got, tt.expected)
			}
		})
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: &Config{
				Port:             8080,
				Host:             "localhost",
				DatabasePoolSize: 10,
				APITimeout:       30,
				APIRateLimit:     100,
				ShutdownTimeout:  10,
			},
			wantErr: false,
		},
		{
			name: "invalid port - zero",
			cfg: &Config{
				Port:             0,
				Host:             "localhost",
				DatabasePoolSize: 10,
			},
			wantErr: true,
		},
		{
			name: "invalid port - negative",
			cfg: &Config{
				Port:             -1,
				Host:             "localhost",
				DatabasePoolSize: 10,
			},
			wantErr: true,
		},
		{
			name: "invalid port - too high",
			cfg: &Config{
				Port:             70000,
				Host:             "localhost",
				DatabasePoolSize: 10,
			},
			wantErr: true,
		},
		{
			name: "valid port boundary - 1",
			cfg: &Config{
				Port:             1,
				Host:             "localhost",
				DatabasePoolSize: 10,
			},
			wantErr: false,
		},
		{
			name: "valid port boundary - 65535",
			cfg: &Config{
				Port:             65535,
				Host:             "localhost",
				DatabasePoolSize: 10,
			},
			wantErr: false,
		},
		{
			name: "empty host",
			cfg: &Config{
				Port:             8080,
				Host:             "",
				DatabasePoolSize: 10,
			},
			wantErr: true,
		},
		{
			name: "invalid database pool size - zero",
			cfg: &Config{
				Port:             8080,
				Host:             "localhost",
				DatabasePoolSize: 0,
			},
			wantErr: true,
		},
		{
			name: "invalid database pool size - negative",
			cfg: &Config{
				Port:             8080,
				Host:             "localhost",
				DatabasePoolSize: -5,
			},
			wantErr: true,
		},
		{
			name: "invalid API timeout - negative",
			cfg: &Config{
				Port:             8080,
				Host:             "localhost",
				DatabasePoolSize: 10,
				APITimeout:       -1,
			},
			wantErr: true,
		},
		{
			name: "valid API timeout - zero",
			cfg: &Config{
				Port:             8080,
				Host:             "localhost",
				DatabasePoolSize: 10,
				APITimeout:       0,
			},
			wantErr: false,
		},
		{
			name: "invalid API rate limit - negative",
			cfg: &Config{
				Port:             8080,
				Host:             "localhost",
				DatabasePoolSize: 10,
				APIRateLimit:     -10,
			},
			wantErr: true,
		},
		{
			name: "invalid shutdown timeout - negative",
			cfg: &Config{
				Port:             8080,
				Host:             "localhost",
				DatabasePoolSize: 10,
				ShutdownTimeout:  -5,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfig(tt.cfg)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	// Save original environment variables
	originalEnv := make(map[string]string)
	envVars := []string{
		"PORT", "HOST", "DEBUG", "ENABLE_LOGGING",
		"DATABASE_URL", "DATABASE_POOL_SIZE",
		"API_TIMEOUT", "API_RATE_LIMIT", "SHUTDOWN_TIMEOUT",
	}
	for _, env := range envVars {
		if val, exists := os.LookupEnv(env); exists {
			originalEnv[env] = val
		}
	}

	// Restore environment variables after tests
	defer func() {
		for env, val := range originalEnv {
			os.Setenv(env, val)
		}
		for _, env := range envVars {
			if _, exists := originalEnv[env]; !exists {
				os.Unsetenv(env)
			}
		}
	}()

	tests := []struct {
		name    string
		setup   func()
		cleanup func()
		want    *Config
		wantErr bool
	}{
		{
			name: "load defaults",
			setup: func() {
				// Clear all relevant env vars
				for _, env := range envVars {
					os.Unsetenv(env)
				}
			},
			want: &Config{
				Port:             8880,
				Host:             "localhost",
				Debug:            false,
				EnableLogging:    true,
				DatabaseURL:      "",
				DatabasePoolSize: 10,
				APITimeout:       30,
				APIRateLimit:     100,
				ShutdownTimeout:  10,
			},
			wantErr: false,
		},
		{
			name: "load from environment variables",
			setup: func() {
				os.Setenv("PORT", "9000")
				os.Setenv("HOST", "example.com")
				os.Setenv("DEBUG", "true")
				os.Setenv("DATABASE_POOL_SIZE", "20")
				os.Setenv("API_TIMEOUT", "60")
				os.Setenv("SHUTDOWN_TIMEOUT", "30")
			},
			cleanup: func() {
				os.Unsetenv("PORT")
				os.Unsetenv("HOST")
				os.Unsetenv("DEBUG")
				os.Unsetenv("DATABASE_POOL_SIZE")
				os.Unsetenv("API_TIMEOUT")
				os.Unsetenv("SHUTDOWN_TIMEOUT")
			},
			want: &Config{
				Port:             9000,
				Host:             "example.com",
				Debug:            true,
				EnableLogging:    true,
				DatabaseURL:      "",
				DatabasePoolSize: 20,
				APITimeout:       60,
				APIRateLimit:     100,
				ShutdownTimeout:  30,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}
			if tt.cleanup != nil {
				defer tt.cleanup()
			}

			got, err := LoadConfig()
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.want != nil {
				if got.Port != tt.want.Port {
					t.Errorf("LoadConfig() Port = %v, want %v", got.Port, tt.want.Port)
				}
				if got.Host != tt.want.Host {
					t.Errorf("LoadConfig() Host = %v, want %v", got.Host, tt.want.Host)
				}
				if got.Debug != tt.want.Debug {
					t.Errorf("LoadConfig() Debug = %v, want %v", got.Debug, tt.want.Debug)
				}
				if got.EnableLogging != tt.want.EnableLogging {
					t.Errorf("LoadConfig() EnableLogging = %v, want %v", got.EnableLogging, tt.want.EnableLogging)
				}
				if got.DatabasePoolSize != tt.want.DatabasePoolSize {
					t.Errorf("LoadConfig() DatabasePoolSize = %v, want %v", got.DatabasePoolSize, tt.want.DatabasePoolSize)
				}
				if got.APITimeout != tt.want.APITimeout {
					t.Errorf("LoadConfig() APITimeout = %v, want %v", got.APITimeout, tt.want.APITimeout)
				}
				if got.APIRateLimit != tt.want.APIRateLimit {
					t.Errorf("LoadConfig() APIRateLimit = %v, want %v", got.APIRateLimit, tt.want.APIRateLimit)
				}
				if got.ShutdownTimeout != tt.want.ShutdownTimeout {
					t.Errorf("LoadConfig() ShutdownTimeout = %v, want %v", got.ShutdownTimeout, tt.want.ShutdownTimeout)
				}
			}
		})
	}
}
