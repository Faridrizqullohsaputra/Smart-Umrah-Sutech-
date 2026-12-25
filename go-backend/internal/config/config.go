package config

import (
	"os"
)

type Config struct {
	Port      string
	DBPath    string
	UploadDir string
	BaseDir   string
}

func Load() Config {
	port := getenv("PORT", "8080")
	dbPath := getenv("DB_PATH", "storage/sutech.db")
	uploadDir := getenv("UPLOAD_DIR", "storage/uploads")
	return Config{
		Port:      port,
		DBPath:    dbPath,
		UploadDir: uploadDir,
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
