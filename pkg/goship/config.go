package goship

import (
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

// Config is the top-level configuration struct.
type Config struct {
	App    AppConfig    `mapstructure:"app" validate:"required"`
	Server ServerConfig `mapstructure:"server" validate:"required"`
	JWT    JWTConfig    `mapstructure:"jwt" validate:"required"`
}

// AppConfig holds application-specific configuration.
type AppConfig struct {
	Name string `mapstructure:"name" validate:"required"`
	Env  string `mapstructure:"env" validate:"required,oneof=development production"`
}

// ServerConfig holds HTTP server-specific configuration.
type ServerConfig struct {
	Port            string        `mapstructure:"port" validate:"required,numeric"`
	ReadTimeout     time.Duration `mapstructure:"readTimeout"`
	WriteTimeout    time.Duration `mapstructure:"writeTimeout"`
	IdleTimeout     time.Duration `mapstructure:"idleTimeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdownTimeout"`
}

// JWTConfig holds JWT-specific configuration.
type JWTConfig struct {
	Secret string        `mapstructure:"secret" validate:"required"`
	TTL    time.Duration `mapstructure:"ttl"`
}

// LoadConfig loads configuration from file and environment variables.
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
	viper.SetDefault("server.readTimeout", "5s")
	viper.SetDefault("server.writeTimeout", "10s")
	viper.SetDefault("server.idleTimeout", "120s")
	viper.SetDefault("server.shutdownTimeout", "15s")
	viper.SetDefault("jwt.secret", "default-super-secret-key-change-me")
	viper.SetDefault("jwt.ttl", "1h")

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

// Validate performs validation on the configuration struct.
func (c *Config) Validate() error {
	validate := validator.New()
	return validate.Struct(c)
}

