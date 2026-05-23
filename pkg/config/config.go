package config

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	DB_DSN string `envconfig:"DB_DSN" default:""`
}

func Load() *Config {
	godotenv.Load()

	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		log.Fatal("config:", err)
	}

	return &cfg
}
