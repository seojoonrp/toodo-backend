// internal/config/config.go

package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv string

	DBURL string
	Port  string

	JWTSecret string

	GoogleWebClientID string
	KakaoAdminKey     string
	AppleBundleID     string
	AppleP8Key        string
	AppleTeamID       string
	AppleKeyID        string
}

var AppConfig *Config

func Load() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system env")
	}

	AppConfig = &Config{
		AppEnv:            os.Getenv("APP_ENV"),
		DBURL:             os.Getenv("DATABASE_URL"),
		Port:              os.Getenv("PORT"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		GoogleWebClientID: os.Getenv("GOOGLE_WEB_CLIENT_ID"),
		KakaoAdminKey:     os.Getenv("KAKAO_ADMIN_KEY"),
		AppleBundleID:     os.Getenv("APPLE_BUNDLE_ID"),
		AppleP8Key:        os.Getenv("APPLE_P8_KEY"),
		AppleTeamID:       os.Getenv("APPLE_TEAM_ID"),
		AppleKeyID:        os.Getenv("APPLE_KEY_ID"),
	}
}
