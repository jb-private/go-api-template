package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig      `mapstructure:"app"`
	HTTP     HTTPConfig     `mapstructure:"http"`
	Database DatabaseConfig `mapstructure:"database"`
	Features FeaturesConfig `mapstructure:"features"`
}

type AppConfig struct{ Name, Environment string }
type HTTPConfig struct {
	Host                                       string
	Port                                       int
	ReadTimeout, WriteTimeout, ShutdownTimeout time.Duration
}
type DatabaseConfig struct {
	Enabled            bool
	Driver, DSN        string
	MaxOpenConnections int
}
type Toggle struct{ Enabled bool }
type CloudConfig struct{ Provider string }
type FeaturesConfig struct {
	JWT, Redis, Kafka, GRPC Toggle
	Cloud                   CloudConfig
}

func Default() Config {
	return Config{
		App:      AppConfig{Name: "go-api-template", Environment: "local"},
		HTTP:     HTTPConfig{Host: "0.0.0.0", Port: 8080, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second, ShutdownTimeout: 10 * time.Second},
		Database: DatabaseConfig{Driver: "postgres", MaxOpenConnections: 20},
		Features: FeaturesConfig{Cloud: CloudConfig{Provider: "none"}},
	}
}

func Load(path string) (Config, error) {
	v := viper.New()
	defaults := Default()
	v.SetDefault("app.name", defaults.App.Name)
	v.SetDefault("app.environment", defaults.App.Environment)
	v.SetDefault("http.host", defaults.HTTP.Host)
	v.SetDefault("http.port", defaults.HTTP.Port)
	v.SetDefault("http.readtimeout", defaults.HTTP.ReadTimeout)
	v.SetDefault("http.writetimeout", defaults.HTTP.WriteTimeout)
	v.SetDefault("http.shutdowntimeout", defaults.HTTP.ShutdownTimeout)
	v.SetDefault("database.driver", defaults.Database.Driver)
	v.SetDefault("database.maxopenconnections", defaults.Database.MaxOpenConnections)
	v.SetDefault("features.cloud.provider", defaults.Features.Cloud.Provider)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	if path != "" {
		v.SetConfigFile(path)
		if err := v.ReadInConfig(); err != nil {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.HTTP.Port < 1 || c.HTTP.Port > 65535 {
		return fmt.Errorf("http.port must be between 1 and 65535")
	}
	switch c.Features.Cloud.Provider {
	case "none", "aws", "gcp":
	default:
		return fmt.Errorf("features.cloud.provider must be none, aws, or gcp")
	}
	if c.Database.Enabled && strings.TrimSpace(c.Database.DSN) == "" {
		return fmt.Errorf("database.dsn is required when database is enabled")
	}
	return nil
}
