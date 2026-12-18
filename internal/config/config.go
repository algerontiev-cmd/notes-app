package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort  string
	DatabaseUrl string
	JWTSecret   string
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	JWTSecret := os.Getenv("JWT_SECRET")
	if JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is not set")
	}
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = ":8080"
	}
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		return nil, fmt.Errorf("DATABASE_URL is not set")
	}
	return &Config{
		ServerPort:  port,
		DatabaseUrl: dbUrl,
		JWTSecret:   JWTSecret,
	}, nil
}
