// internal/config/config.go

package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBURL string
	Port  string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system env")
	}

	return &Config{
		DBURL: os.Getenv("DATABASE_URL"),
		Port:  os.Getenv("PORT"),
	}
}
