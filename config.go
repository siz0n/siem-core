package main

import (
	"os"
)

type Config struct {
	DBHost string //экспортируемые (пабилк)
	DBPort string
	DBName string
	HTTPAddr string

	User string
	Pass string
}

func LoadConfig() Config {
	cfg := Config{
		DBHost: getenv("SIEM_DB_HOST", "127.0.0.1"),
		DBPort: getenv("SIEM_DB_PORT", "5000"),
		DBName: getenv("SIEM_DB_NAME", "mydb"),
		HTTPAddr: getenv("SIEM_HTTP_ADDR", ":8080"),
		User: getenv("SIEM_USER", "admin"),
		Pass: getenv("SIEM_PASS", "admin"),
	}
	return cfg
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
