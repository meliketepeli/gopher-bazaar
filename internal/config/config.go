// Package config loads runtime settings from environment variables.
//
// NOTE: Several defaults below are intentionally weak. See docs/CHALLENGES.md.
package config

import "os"

// Config holds all runtime settings.
type Config struct {
	Addr       string `json:"addr"`
	MongoURI   string `json:"mongo_uri"`
	DBName     string `json:"db_name"`
	JWTSecret  string `json:"jwt_secret"`
	InvoiceDir string `json:"invoice_dir"`
	Debug      bool   `json:"debug"`
}

// Load reads configuration from the environment, falling back to defaults.
func Load() Config {
	return Config{
		Addr:     getenv("ADDR", ":8080"),
		MongoURI: getenv("MONGO_URI", "mongodb://localhost:27017"),
		DBName:   getenv("DB_NAME", "gopherbazaar"),
		// GB-13: a short dictionary word is used as the HMAC secret.
		JWTSecret:  getenv("JWT_SECRET", "sunshine"),
		InvoiceDir: getenv("INVOICE_DIR", "./data/invoices"),
		// GB-16: debug mode (and its endpoints) is on unless explicitly disabled.
		Debug: getenv("DEBUG", "true") == "true",
	}
}

func getenv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
