package config

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v2"
)

type Config struct {
	Server    Server    `yaml:"server"`
	Database  Database  `yaml:"database"`
	JWT       JWT       `yaml:"jwt"`
	RateLimit RateLimit `yaml:"rateLimit"`
}

type Server struct {
	Address string `yaml:"Address"`
	Host    string `yaml:"host"`
	Origin  string `yaml:"origin"`
}

type Database struct {
	Port     string `yaml:"port"`
	Host     string `yaml:"host"`
	Username string `yaml:"user"`
	Password string `yaml:"pass"`
	DB       string `yaml:"db"`
	Driver   string `yaml:"driver"`
}

type JWT struct {
	Secret string `yaml:"secret"`
}

type RateLimit struct {
	RequestsPerSecond float64 `yaml:"requestsPerSecond"`
	Burst             int     `yaml:"burst"`
}

var currentConfig = Config{
	Server: Server{
		Address: ":8090",
		Host:    "localhost",
		Origin:  "http://localhost:8280",
	},
	Database: Database{
		Username: "db",
		Password: "pass",
		DB:       "dm_campaign_manager",
		Driver:   "mysql",
	},
	RateLimit: RateLimit{
		RequestsPerSecond: 10,
		Burst:             20,
	},
}

func GetEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func InitConfig() {

	env := GetEnv("ENV", "local")

	if env == "local" {
		log.Println("Initializing config from local files")
		// For local dev read from config
		f, err := os.Open("config/config.yml")
		if err != nil {
			log.Println(fmt.Sprintf("Error opening config: %s", err.Error()))
		}
		defer f.Close()

		decoder := yaml.NewDecoder(f)
		err = decoder.Decode(&currentConfig)
		if err != nil {
			log.Println(fmt.Sprintf("Error decoding config: %s", err.Error()))
		}
	} else {
		log.Println("Initializing config from environment variables")
		// For deployment read from environment variables
		currentConfig.Server.Host = GetEnv("HOST", "localhost")
		currentConfig.Server.Address = GetEnv("ADDRESS", ":8090")
		currentConfig.Server.Origin = GetEnv("ORIGIN", "http://localhost:8280")
		currentConfig.Database.Host = GetEnv("DB_HOST", "localhost")
		currentConfig.Database.Port = GetEnv("DB_PORT", "3306")
		currentConfig.Database.DB = GetEnv("DB_NAME", "dm_campaign_manager")
		currentConfig.Database.Username = GetEnv("DB_USERNAME", "db")
		currentConfig.Database.Password = GetEnv("DB_PASSWORD", "pass")
		currentConfig.RateLimit.RequestsPerSecond = getFloatEnv("RATE_LIMIT_RPS", 10)
		currentConfig.RateLimit.Burst = getIntEnv("RATE_LIMIT_BURST", 20)
	}
}

func getFloatEnv(key string, fallback float64) float64 {
	if value, ok := os.LookupEnv(key); ok {
		var f float64
		if _, err := fmt.Sscanf(value, "%f", &f); err == nil {
			return f
		}
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	if value, ok := os.LookupEnv(key); ok {
		var i int
		if _, err := fmt.Sscanf(value, "%d", &i); err == nil {
			return i
		}
	}
	return fallback
}

func Cfg() Config {
	return currentConfig
}

func Origin() string {
	return currentConfig.Server.Origin
}

func DBDriver() string {
	return currentConfig.Database.Driver
}

func DBConnectString() string {
	return currentConfig.Database.Username + ":" + currentConfig.Database.Password + "@/" + currentConfig.Database.DB
}
