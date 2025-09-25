package goship

import (
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

// PprofProtectionConfig defines security mechanisms for pprof debugging endpoints.
type PprofProtectionConfig struct {
	// BasicAuth credentials in a map of username -> password.
	BasicAuth   map[string]string `mapstructure:"basicAuth"`
	// APIKey is a secret key expected in the X-API-Key header.
	APIKey      string            `mapstructure:"apiKey"`
	// IPWhitelist is a list of allowed client IP addresses.
	IPWhitelist []string          `mapstructure:"ipWhitelist"`
}

// PprofConfig holds configuration for the pprof debugging endpoints.
type PprofConfig struct {
	Enabled    bool                  `mapstructure:"enabled"`
	Protection PprofProtectionConfig `mapstructure:"protection"`
}

// AppConfig holds application-specific settings.
type AppConfig struct {
	Name string `mapstructure:"name" validate:"required"`
	Env  string `mapstructure:"env" validate:"required,oneof=development production"`
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Port            string        `mapstructure:"port" validate:"required,numeric"`
	ReadTimeout     time.Duration `mapstructure:"readTimeout" validate:"required"`
	WriteTimeout    time.Duration `mapstructure:"writeTimeout" validate:"required"`
	IdleTimeout     time.Duration `mapstructure:"idleTimeout" validate:"required"`
	ShutdownTimeout time.Duration `mapstructure:"shutdownTimeout" validate:"required"`
}

// JWTConfig holds JWT authentication configuration.
type JWTConfig struct {
	Secret string        `mapstructure:"secret" validate:"required,min=32"`
	TTL    time.Duration `mapstructure:"ttl" validate:"required"`
}

// MetricsConfig holds configuration for Prometheus metrics.
type MetricsConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

// Config is the top-level configuration struct for the entire application.
type Config struct {
	App     AppConfig     `mapstructure:"app" validate:"required"`
	Server  ServerConfig  `mapstructure:"server" validate:"required"`
	JWT     JWTConfig     `mapstructure:"jwt" validate:"required"`
	Metrics MetricsConfig `mapstructure:"metrics"`
	Pprof   PprofConfig   `mapstructure:"pprof"`
}

// LoadConfig loads configuration from a file at the given path and merges it
// with environment variables. It also sets default values and performs validation.
func LoadConfig(path string) (*Config, error) {
	v := viper.New()
	v.AddConfigPath(path)
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AutomaticEnv()
	v.SetEnvPrefix("GOSHIP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_")) // Use strings.NewReplacer for consistency with original

	// Set default values
	v.SetDefault("app.name", "goship-app")
	v.SetDefault("app.env", "development")
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.readTimeout", "5s")
	v.SetDefault("server.writeTimeout", "10s")
	v.SetDefault("server.idleTimeout", "120s")
	v.SetDefault("server.shutdownTimeout", "5s")
	v.SetDefault("jwt.ttl", "1h")
	v.SetDefault("metrics.enabled", false)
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

// Validate performs structural validation on the Config instance.
func (c *Config) Validate() error {
	validate := validator.New()
	return validate.Struct(c)
}
