package config

import (
	"errors"
	"io/fs"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Environment string

const EnvDev Environment = "dev"

func (e Environment) IsDev() bool { return e == EnvDev }

type Config struct {
	Environment     Environment   `env:"ENVIRONMENT" envDefault:"dev"`
	HTTPAddress     string        `env:"HTTP_ADDRESS" envDefault:":8080"`
	GracefulTimeout time.Duration `env:"GRACEFUL_TIMEOUT" envDefault:"15s"`
	DatabaseURL     string        `env:"DATABASE_URL,required,notEmpty"`
	AuthTokens      string        `env:"AUTH_TOKENS,required,notEmpty"`
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, err
	}
	return env.ParseAs[Config]()
}
