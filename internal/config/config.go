package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                     string
	SupabaseURL              string
	SupabaseKey              string
	VirusTotalAPIKey         string
	GoogleSafeBrowsingAPIKey string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, reading from environment variables")
	}

	return &Config{
		Port:                     getEnv("PORT", "8080"),
		SupabaseURL:              getEnv("SUPABASE_URL", ""),
		SupabaseKey:              getEnv("SUPABASE_KEY", ""),
		VirusTotalAPIKey:         getEnv("VIRUSTOTAL_API_KEY", ""),
		GoogleSafeBrowsingAPIKey: getEnv("GOOGLE_SAFE_BROWSING_API_KEY", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
