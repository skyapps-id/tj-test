package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName         string
	ServerPort      string
	LogLevel        string
	ShutdownTimeout time.Duration
	EnableSwagger   bool

	DB struct {
		Host     string
		Port     string
		User     string
		Password string `log:"sensitive"`
		Name     string
		LogLevel string
	}

	MQTT struct {
		// Broker is a URL such as tcp://localhost:1883.
		Broker   string
		ClientID string
		// LocationTopic is the subscription; + matches one vehicle_id.
		LocationTopic string
	}

	RabbitMQ struct {
		URL             string `log:"sensitive"`
		Exchange        string
		GeofenceQueue   string
		GeofenceRouting string
		// Prefetch and Concurrency apply to the worker's consumer.
		Prefetch    int
		Concurrency int
	}

	// BusEmulator configures cmd/bus_emulator.
	BusEmulator struct {
		VehicleIDs []string
		Interval   time.Duration
		// StepMeters is how far a bus moves per message.
		StepMeters float64
	}
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		AppName:         getEnv("APP_NAME", "fleet-management"),
		ServerPort:      getEnv("SERVER_PORT", "8080"),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
		ShutdownTimeout: getEnvDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
		EnableSwagger:   getEnv("ENABLE_SWAGGER", "true") == "true",
	}

	cfg.DB.Host = getEnv("DB_HOST", "localhost")
	cfg.DB.Port = getEnv("DB_PORT", "5432")
	cfg.DB.User = getEnv("DB_USER", "postgres")
	cfg.DB.Password = getEnv("DB_PASSWORD", "postgres")
	cfg.DB.Name = getEnv("DB_NAME", "fleet")
	cfg.DB.LogLevel = getEnv("DB_LOG_LEVEL", "warn")

	cfg.MQTT.Broker = getEnv("MQTT_BROKER", "tcp://localhost:1883")
	cfg.MQTT.ClientID = getEnv("MQTT_CLIENT_ID", "fleet-server")
	cfg.MQTT.LocationTopic = getEnv("MQTT_LOCATION_TOPIC", "/fleet/vehicle/+/location")

	cfg.RabbitMQ.URL = getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	cfg.RabbitMQ.Exchange = getEnv("RABBITMQ_EXCHANGE", "fleet.events")
	cfg.RabbitMQ.GeofenceQueue = getEnv("RABBITMQ_GEOFENCE_QUEUE", "geofence_alerts")
	cfg.RabbitMQ.GeofenceRouting = getEnv("RABBITMQ_GEOFENCE_ROUTING_KEY", "geofence.entry")
	cfg.RabbitMQ.Prefetch = getEnvInt("RABBITMQ_PREFETCH", 10)
	cfg.RabbitMQ.Concurrency = getEnvInt("RABBITMQ_CONCURRENCY", 1)

	cfg.BusEmulator.VehicleIDs = getEnvSlice("VEHICLE_IDS", []string{"B1234XYZ"})
	cfg.BusEmulator.Interval = getEnvDuration("PUBLISH_INTERVAL", 2*time.Second)
	cfg.BusEmulator.StepMeters = getEnvFloat("STEP_METERS", 30)

	return cfg
}

func (c *Config) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.DB.Host, c.DB.Port, c.DB.User, c.DB.Password, c.DB.Name)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if v := os.Getenv(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

func getEnvSlice(key string, fallback []string) []string {
	if v := os.Getenv(key); v != "" {
		parts := strings.Split(v, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if t := strings.TrimSpace(p); t != "" {
				out = append(out, t)
			}
		}
		return out
	}
	return fallback
}
