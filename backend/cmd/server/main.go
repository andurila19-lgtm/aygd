package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/pp-kammi/aygd-summit-2027/backend/internal/handler"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/middleware"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/service"
)

func main() {
	port := getEnv("PORT", "8080")
	dbPath := getEnv("DB_PATH", "./data/registrations.csv")
	cmsPath := getEnv("CMS_PATH", "./data/cms_content.json")
	cmsAdminToken := getEnv("CMS_ADMIN_TOKEN", "aygd-admin-2027")
	webhookURL := os.Getenv("WEBHOOK_URL")
	allowedOrigins := strings.Split(getEnv("ALLOWED_ORIGINS", "http://localhost:4321,https://aygdsummit.org"), ",")

	storage, err := service.NewCSVStorage(dbPath, webhookURL)
	if err != nil {
		log.Fatalf("failed to initialize storage: %v", err)
	}

	cmsStore, err := service.NewCMSStore(cmsPath)
	if err != nil {
		log.Fatalf("failed to initialize cms store: %v", err)
	}

	adminNotifyEmail := getEnv("ADMIN_NOTIFY_EMAIL", "andurilamadgeger@gmail.com")
	mailer := service.NewMailerFromEnv()
	regHandler := handler.NewRegistrationHandler(storage, mailer, adminNotifyEmail, cmsAdminToken)
	cmsHandler := handler.NewCMSHandler(cmsStore, cmsAdminToken)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"service":"AYGD Summit 2027 API","status":"running","endpoints":["GET /api/v1/health","GET /api/v1/cms/content","PUT /api/v1/cms/content","POST /api/v1/registrations/delegate","POST /api/v1/registrations/partner"]}`))
	})
	mux.HandleFunc("GET /api/v1/health", regHandler.Health)
	mux.HandleFunc("POST /api/v1/registrations/delegate", regHandler.RegisterDelegate)
	mux.HandleFunc("POST /api/v1/registrations/partner", regHandler.RegisterPartner)
	mux.HandleFunc("GET /api/v1/registrations/status", regHandler.GetRegistrationStatus)
	mux.HandleFunc("GET /api/v1/cms/content", cmsHandler.GetContent)
	mux.HandleFunc("PUT /api/v1/cms/content", cmsHandler.UpdateContent)
	mux.HandleFunc("GET /api/v1/admin/registrations", regHandler.ListRegistrations)
	mux.HandleFunc("POST /api/v1/admin/checkin", regHandler.CheckIn)
	mux.HandleFunc("POST /api/v1/admin/status", regHandler.UpdateSelectionStatus)

	wrapped := middleware.CORS(allowedOrigins, middleware.RateLimit(30, time.Minute, mux))

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      wrapped,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("AYGD Summit 2027 API listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
