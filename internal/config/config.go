package config

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	AppPort   string
	DBHost    string
	DBPort    string
	DBUser    string
	DBPass    string
	DBName    string
	DBSSL     string
	JWTSecret string
}

func LoadConfig() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Fatal("Error reading config")
	}

	return &Config{
		AppPort:   viper.GetString("APP_PORT"),
		DBHost:    viper.GetString("DB_HOST"),
		DBPort:    viper.GetString("DB_PORT"),
		DBUser:    viper.GetString("DB_USER"),
		DBPass:    viper.GetString("DB_PASSWORD"),
		DBName:    viper.GetString("DB_NAME"),
		DBSSL:     viper.GetString("DB_SSLMODE"),
		JWTSecret: viper.GetString("JWT_SECRET"),
	}
}
