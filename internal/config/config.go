package config

import (
	"fmt"
	"os"
)

type Config struct {
	Host     string
	Port     string
	DataPath string
}

func Load() *Config {
	cfg := &Config{
		Host:     getEnv("HOST", "0.0.0.0"),
		Port:     getEnv("PORT", "8080"),
		DataPath: getEnv("DATA_PATH", "CPdescarga.xml"),
	}
	return cfg
}

func (c *Config) Address() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
