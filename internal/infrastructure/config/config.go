package config

import (
	"log"
	"time"

	"github.com/spf13/viper"
)

type configuration struct {
	ServiceEnvironment string
	ServiceName        string
	ServicePort        string
	ServiceLogLevel    int

	DBHost                  string
	DBPort                  string
	DBName                  string
	DBUser                  string
	DBPassword              string
	DBSSLMode               string
	DBMaxIdleConnection     int
	DBMaxOpenConnection     int
	DBConnectionMaxIdleTime time.Duration
	DBConnectionMaxLifeTime time.Duration

	AdminAPIKey   string
	ServiceAPIKey string
}

var config *configuration

func GetServiceEnvironment() string {
	return config.ServiceEnvironment
}

func GetServiceName() string {
	return config.ServiceName
}

func GetServicePort() string {
	return config.ServicePort
}

func GetServiceLogLevel() int {
	return config.ServiceLogLevel
}

func GetDBHost() string {
	return config.DBHost
}

func GetDBPort() string {
	return config.DBPort
}

func GetDBName() string {
	return config.DBName
}

func GetDBUser() string {
	return config.DBUser
}

func GetDBPassword() string {
	return config.DBPassword
}

func GetDBSSLMode() string {
	return config.DBSSLMode
}

func GetDBMaxIdleConnection() int {
	return config.DBMaxIdleConnection
}

func GetDBConnectionMaxIdleTime() time.Duration {
	return config.DBConnectionMaxIdleTime
}

func GetDBMaxOpenConnection() int {
	return config.DBMaxOpenConnection
}

func GetDBConnectionMaxLifeTime() time.Duration {
	return config.DBConnectionMaxLifeTime
}

func GetAPIAdminKey() string {
	return config.AdminAPIKey
}

func GetServiceAPIKey() string {
	return config.ServiceAPIKey
}

func init() {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	config = &configuration{
		ServiceEnvironment: viper.GetString("SERVICE_ENV"),
		ServiceName:        viper.GetString("SERVICE_NAME"),
		ServicePort:        viper.GetString("SERVICE_PORT"),
		ServiceLogLevel:    viper.GetInt("SERVICE_LOG_LEVEL"),

		DBHost:                  viper.GetString("DB_HOST"),
		DBPort:                  viper.GetString("DB_PORT"),
		DBName:                  viper.GetString("DB_NAME"),
		DBUser:                  viper.GetString("DB_USER"),
		DBPassword:              viper.GetString("DB_PASSWORD"),
		DBSSLMode:               viper.GetString("DB_SSL_MODE"),
		DBMaxIdleConnection:     viper.GetInt("DB_MAX_IDLE_CONN"),
		DBMaxOpenConnection:     viper.GetInt("DB_MAX_OPEN_CONN"),
		DBConnectionMaxIdleTime: viper.GetDuration("DB_CONN_MAX_IDLE_TIME"),
		DBConnectionMaxLifeTime: viper.GetDuration("DB_CONN_MAX_LIFE_TIME"),

		AdminAPIKey:   viper.GetString("ADMIN_API_KEY"),
		ServiceAPIKey: viper.GetString("SERVICE_API_KEY"),
	}
}
