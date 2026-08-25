package config

import (
	"context"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Address         string
	MinPurity       float64
	MaxAggregation  float64
	MinCrystalScore float64
	MinResolution   float64
	MinCompleteness float64
	MinSignal       float64
	ReminderEvery   time.Duration
}

func Load() Config {
	return Config{
		Address:         envString("CRYSTAL_ADDR", ":8080"),
		MinPurity:       envFloat("CRYSTAL_MIN_PURITY", 92),
		MaxAggregation:  envFloat("CRYSTAL_MAX_AGGREGATION", 8),
		MinCrystalScore: envFloat("CRYSTAL_MIN_CRYSTAL_SCORE", 0.68),
		MinResolution:   envFloat("CRYSTAL_MIN_RESOLUTION", 2.8),
		MinCompleteness: envFloat("CRYSTAL_MIN_COMPLETENESS", 90),
		MinSignal:       envFloat("CRYSTAL_MIN_SIGNAL", 2),
		ReminderEvery:   envDuration("CRYSTAL_REMINDER_INTERVAL", 30*time.Second),
	}
}

func (config Config) ReminderContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return context.WithoutCancel(ctx)
}

func envString(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envFloat(key string, fallback float64) float64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed < time.Second {
		return fallback
	}
	return parsed
}
