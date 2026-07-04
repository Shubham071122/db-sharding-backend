package config

import (
	"os"

	"github.com/joho/godotenv"
)

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

type Config struct {
	Port string

	Shard1 DatabaseConfig
	Shard2 DatabaseConfig
}

func LoadConfig() Config {
	_ = godotenv.Load()

	return Config{
		Port: os.Getenv("PORT"),

		Shard1: DatabaseConfig{
			Host:     os.Getenv("SHARD1_HOST"),
			Port:     os.Getenv("SHARD1_PORT"),
			User:     os.Getenv("SHARD1_USER"),
			Password: os.Getenv("SHARD1_PASSWORD"),
			Name:     os.Getenv("SHARD1_DB"),
		},

		Shard2: DatabaseConfig{
			Host:     os.Getenv("SHARD2_HOST"),
			Port:     os.Getenv("SHARD2_PORT"),
			User:     os.Getenv("SHARD2_USER"),
			Password: os.Getenv("SHARD2_PASSWORD"),
			Name:     os.Getenv("SHARD2_DB"),
		},
	}
}