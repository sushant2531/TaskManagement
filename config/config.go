package config

import (
	"fmt"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

const (
	DatabaseURL          = "DATABASE_URL"
	DefaultDatabaseURL   = "postgresql://auth:auth@postgres:5432/tasks?sslmode=disable"
	ServerHost           = "SERVER_HOST"
	ServerPort           = "SERVER_PORT"
	DueDate              = "DUE_DATE"
	DefaultDueDateBuffer = 5 * time.Minute
)

func LoadConfig(configFilePath string) {
	viper.SetConfigFile(configFilePath)
	log.Println("Reading config")
	if err := viper.ReadInConfig(); err != nil {
		log.Println("config file not found, env vars will be used")
	}
	viper.AutomaticEnv() // overrides config file parameters with env variables
	viper.SetDefault(DatabaseURL, DefaultDatabaseURL)
	viper.SetDefault(ServerHost, "localhost")
	viper.SetDefault(ServerPort, 8080)
	viper.SetDefault(DueDate, DefaultDueDateBuffer)
	fmt.Println("Config:", viper.ConfigFileUsed())
}
