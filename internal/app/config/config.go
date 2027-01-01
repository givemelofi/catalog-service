package config

import (
	"log"

	"github.com/joho/godotenv"
    "github.com/kelseyhightower/envconfig"

	"github.com/givemelofi/catalog-service/internal/app/config/section"
)


type Config struct {
	Monitor section.Monitor
	Processor section.Processor
	Repository section.Repository
}

var Root Config

func Load() {
	_ = godotenv.Load()


	if err := envconfig.Process("APP", &Root); err != nil {
		log.Fatalf("error read .env: %v", err)
	}
}