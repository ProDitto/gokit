package goship

import (
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

// PprofProtectionConfig defines security mechanisms for pprof.
type PprofProtectionConfig struct {
	BasicAuth   map[string]string `mapstructure:"basic_auth" validate:""`
	APIKey      string            `mapstructure:"api_key" validate:""`
	IPWhitelist []string          `mapstructure:"ip_whitelist" validate:""`
}

// PprofConfig holds configuration for the pprof debugging endpoints.
type PprofConfig struct {
	Enabled    bool                  `mapstructure:"enabled" validate:""`
	Protection PprofProtectionConfig `mapstructure:"protection" validate:""`
}

// AppConfig holds application-specific configuration.
type AppConfig struct {
	Name string `mapstructure:"name" validate:"required"`
	Env  string `mapstructure:"env" validate:"required,oneof=development production"`
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Port            string        `mapstructure:"port" validate:"required,numeric"`
	ReadTimeout     time.Duration `mapstructure:"read_timeout" validate:"required"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout" validate:"required"`
	IdleTimeout     time.Duration `mapstructure:"idle_timeout" validate:"required"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout" validate:"required"`
}

// JWTConfig holds JWT authentication configuration.
type JWTConfig struct {
	Secret string        `mapstructure:"secret" validate:"required"`
	TTL    time.Duration `mapstructure:"ttl" validate:"required"`
}

// MetricsConfig holds configuration for Prometheus metrics.
type MetricsConfig struct {
	Enabled bool `mapstructure:"enabled" validate:""`
}

// Config is the top-level configuration struct for the application.
type Config struct {
	App     AppConfig     `mapstructure:"app" validate:"required"`
	Server  ServerConfig  `mapstructure:"server" validate:"required"`
	JWT     JWTConfig     `mapstructure:"jwt" validate:"required"`
	Metrics MetricsConfig `mapstructure:"metrics" validate:""`
	Pprof   PprofConfig   `mapstructure:"pprof" validate:""`
}

// LoadConfig loads configuration from the specified path.
func LoadConfig(path string) (*Config, error) {
	v := viper.New()
	v.AddConfigPath(path)
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AutomaticEnv()
	v.SetEnvPrefix("GOSHIP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Set default values
	v.SetDefault("app.name", "goship-app")
	v.SetDefault("app.env", "development")
	v.SetDefault("server.port", ":8080")
	v.SetDefault("server.read_timeout", 5*time.Second)
	v.SetDefault("server.write_timeout", 10*time.Second)
	v.SetDefault("server.idle_timeout", 120*time.Second)
	v.SetDefault("server.shutdown_timeout", 15*time.Second)
	// viper.SetDefault("jwt.secret", "default-super-secret-key-change-me")
	v.SetDefault("jwt.ttl", 1*time.Hour)
	v.SetDefault("metrics.enabled", true)
	v.SetDefault("pprof.enabled", false)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Validate performs validation on the Config struct.
func (c *Config) Validate() error {
	validate := validator.New()
	return validate.Struct(c)
}
