package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

type requiredField struct {
	Name  string
	Value string
}

type Config struct {
	Port     string
	Env      string
	Timezone string

	Database       DatabaseConfig
	Redis          RedisConfig
	AI             AIConfig
	Authentication APIAuthenticationConfig
}

// REQUIRED
type DatabaseConfig struct {
	Host         string
	User         string
	Password     string
	Port         string
	Name         string
	MaxOpenConns int
	MaxIdleConns int
	ConnMaxLife  time.Duration
}

// REQUIRED
type RedisConfig struct {
	Host string
	Port string
}

// REQUIRED
type AIConfig struct {
	Key string
}

// REQUIRED
type APIAuthenticationConfig struct {
	Secret     string
	Expiration time.Duration
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:     os.Getenv("APP_PORT"),
		Env:      os.Getenv("APP_ENV"),
		Timezone: getEnvString("APP_TIMEZONE", "America/Sao_Paulo"),

		Database: DatabaseConfig{
			Host:         os.Getenv("DB_HOST"),
			User:         os.Getenv("DB_USER"),
			Port:         os.Getenv("DB_PORT"),
			Password:     os.Getenv("DB_PASSWORD"),
			Name:         os.Getenv("DB_NAME"),
			MaxOpenConns: 25,
			MaxIdleConns: 5,
			ConnMaxLife:  5 * time.Minute,
		},

		Redis: RedisConfig{
			Host: os.Getenv("REDIS_HOST"),
			Port: os.Getenv("REDIS_PORT"),
		},

		AI: AIConfig{
			Key: os.Getenv("AI_KEY"),
		},

		Authentication: APIAuthenticationConfig{
			Secret:     os.Getenv("JWT_SECRET"),
			Expiration: getEnvDuration("JWT_EXPIRATION", 3600),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config.Load: %w", err)
	}

	return cfg, nil
}

func (c *Config) validate() error {
	err := validateRequired(
		requiredField{"APP_PORT", c.Port},

		requiredField{"DB_HOST", c.Database.Host},
		requiredField{"DB_USER", c.Database.User},
		requiredField{"DB_PASSWORD", c.Database.Password},
		requiredField{"DB_PORT", c.Database.Port},
		requiredField{"DB_NAME", c.Database.Name},

		requiredField{"REDIS_HOST", c.Redis.Host},
		requiredField{"REDIS_PORT", c.Redis.Port},

		requiredField{"AI_KEY", c.AI.Key},

		requiredField{"JWT_SECRET", c.Authentication.Secret},
	)

	var errs []error
	if err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

func validateRequired(fields ...requiredField) error {
	var errs []error

	for _, field := range fields {
		if field.Value == "" {
			errs = append(errs, fmt.Errorf("%s is required", field.Name))
		}
	}

	return errors.Join(errs...)
}

func (c *Config) DatabaseURL() string {
	return fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s",
		c.Database.User,
		c.Database.Password,
		c.Database.Host,
		c.Database.Port,
		c.Database.Name,
	)
}

func (c *Config) RedisURL() string {
	return fmt.Sprintf(
		"redis://%s:%s/0",
		c.Redis.Host,
		c.Redis.Port,
	)
}

func (c *Config) IsLocal() bool {
	return c.Env == "local"
}

// --- helpers ---
func getEnvDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}

func getEnvString(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}
