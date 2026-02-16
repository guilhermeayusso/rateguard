package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type RateLimitConfig struct {
	ByIPPerSecond    int
	ByTokenPerSecond int
	BlockFor         time.Duration
}

type RedisConfig struct {
	Host string
	Port string
}

func (r RedisConfig) Addr() string {
	return r.Host + ":" + r.Port
}

type HTTPConfig struct {
	Host string
	Port string
}

func (h HTTPConfig) Addr() string {
	return h.Host + ":" + h.Port
}

type Config struct {
	HTTP      HTTPConfig
	Redis     RedisConfig
	RateLimit RateLimitConfig
}

// Load reads configuration from environment variables.
// It tries to load a .env file, but will continue if it is not present.
func Load() Config {
	if err := godotenv.Overload(); err != nil {
		// ignore missing .env (common in production / CI)
		if strings.Contains(strings.ToLower(err.Error()), "no such file or directory") {
			log.Printf("config: .env not found, reading environment variables only")
		} else {
			log.Printf("config: could not load .env: %v", err)
		}
	}

	cfg := Config{
		HTTP: HTTPConfig{
			Host: envString("HTTP_HOST", "0.0.0.0"),
			Port: envString("HTTP_PORT", "8080"),
		},
		Redis: RedisConfig{
			Host: envString("REDIS_HOST", "localhost"),
			Port: envString("REDIS_PORT", "6379"),
		},
		RateLimit: RateLimitConfig{
			ByIPPerSecond:    envInt("RATE_LIMIT_IP", 10),
			ByTokenPerSecond: envInt("RATE_LIMIT_TOKEN", 20),
			BlockFor:         time.Duration(envInt("BLOCK_DURATION", 60)) * time.Second,
		},
	}

	return cfg
}

func envString(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		log.Printf("config: invalid %s=%q, using default %d", key, v, def)
		return def
	}
	return n
}
