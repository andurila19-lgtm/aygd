package config

import (
	"os"
	"strings"
)

type Config struct {
	Port             string
	DBPath           string
	UploadDir        string
	JWTSecret        string
	AdminEmail       string
	AdminPassword    string
	AdminNotifyEmail string
	CMSAdminToken    string
	AllowedOrigins   []string
	WebhookURL       string
}

func Load() *Config {
	return &Config{
		Port:             getEnv("PORT", "8080"),
		DBPath:           getEnv("DB_PATH", "./data/aygd.db"),
		UploadDir:        getEnv("UPLOAD_DIR", "./uploads"),
		JWTSecret:        getEnv("JWT_SECRET", "aygd-summit-2027-super-secret-jwt-key"),
		AdminEmail:       getEnv("ADMIN_EMAIL", "admin@aygdsummit.org"),
		AdminPassword:    getEnv("ADMIN_PASSWORD", "AYGD2027!Admin"),
		AdminNotifyEmail: getEnv("ADMIN_NOTIFY_EMAIL", "andurilamadgeger@gmail.com"),
		CMSAdminToken:    getEnv("CMS_ADMIN_TOKEN", "aygd-admin-2027"),
		AllowedOrigins:   strings.Split(getEnv("ALLOWED_ORIGINS", "http://localhost:4321,https://testbyreaksy.my.id,https://app.testbyreaksy.my.id,https://scan.testbyreaksy.my.id,https://aygdsummit.org"), ","),
		WebhookURL:       os.Getenv("WEBHOOK_URL"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
