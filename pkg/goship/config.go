package goship

import (
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

// Config is the top-level configuration struct for the application.
type Config struct {
	App     AppConfig     `mapstructure:"app" validate:"required"`
	Server  ServerConfig  `mapstructure:"server" validate:"required"`
	JWT     JWTConfig     `mapstructure:"jwt" validate:"required"`
	Metrics MetricsConfig `mapstructure:"metrics"` // Added from attempted
}

// AppConfig holds application-specific configuration.
type AppConfig struct {
	Name string `mapstructure:"name" validate:"required"`
	Env  string `mapstructure:"env" validate:"required,oneof=development production"`
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Port            string        `mapstructure:"port" validate:"required,numeric"` // Kept original `numeric` validation
	ReadTimeout     time.Duration `mapstructure:"readTimeout"`
	WriteTimeout    time.Duration `mapstructure:"writeTimeout"`
	IdleTimeout     time.Duration `mapstructure:"idleTimeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdownTimeout"`
}

// JWTConfig holds JWT authentication configuration.
type JWTConfig struct {
	Secret string        `mapstructure:"secret" validate:"required"`
	TTL    time.Duration `mapstructure:"ttl" validate:"required"` // Added `validate:"required"` from attempted
}

// MetricsConfig holds configuration for Prometheus metrics.
type MetricsConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

// LoadConfig loads configuration from the specified path.
func LoadConfig(path string) (*Config, error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AutomaticEnv()
	viper.SetEnvPrefix("GOSHIP")

	// Set default values
	viper.SetDefault("app.name", "goship-app")
	viper.SetDefault("app.env", "development")
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.readTimeout", 5*time.Second)   // Adopted time.Duration from attempted
	viper.SetDefault("server.writeTimeout", 10*time.Second)  // Adopted time.Duration from attempted
	viper.SetDefault("server.idleTimeout", 120*time.Second) // Adopted time.Duration from attempted
	viper.SetDefault("server.shutdownTimeout", 15*time.Second) // Adopted time.Duration from attempted
	// viper.SetDefault("jwt.secret", "default-super-secret-key-change-me") // Removed default for security, as in attempted
	viper.SetDefault("jwt.ttl", 1*time.Hour) // Adopted time.Duration from attempted
	viper.SetDefault("metrics.enabled", true) // Added from attempted

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &config, nil
}

// Validate performs validation on the Config struct.
func (c *Config) Validate() error {
	validate := validator.New()
	return validate.Struct(c)
}
