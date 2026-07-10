package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort    string `env:"SERVERPORT" envDefault:"8080"`
	DBHost        string `env:"DBHOST" envDefault:"localhost"`
	DBPort        int    `env:"DBPORT" envDefault:"5432"`
	DBUser        string `env:"DBUSER" envDefault:"postgres"`
	DBPassword    string `env:"DBPASSWORD" envDefault:"postgres"`
	DBName        string `env:"DBNAME" envDefault:"postgres"`
	MigrationPath string `env:"MIGRATIONPATH" envDefault:"./migrations"`
}

func Load() *Config {
	return &Config{
		ServerPort:    getEnv("SERVERPORT", "8080"),
		DBHost:        getEnv("DBHOST", "localhost"),
		DBPort:        getEnvInt("DBPORT", 5432),
		DBUser:        getEnv("DBUSER", "postgres"),
		DBPassword:    getEnv("DBPASSWORD", "postgres"),
		DBName:        getEnv("DBNAME", "postgres"),
		MigrationPath: getEnv("MIGRATIONPATH", "./migrations"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}
