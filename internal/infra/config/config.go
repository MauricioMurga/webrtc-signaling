package config

import "os"

type Config struct {
	HTTP     HTTPConfig
	LogLevel string
}

type HTTPConfig struct {
	Addr string
}

func Load() Config {
	return Config{
		HTTP: HTTPConfig{
			Addr: env("HTTP_ADDR", ":8080"),
		},
		LogLevel: env("LOG_LEVEL", "info"),
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
