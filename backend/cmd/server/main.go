package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/pp-kammi/aygd-summit-2027/backend/internal/config"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/database"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/handler"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/middleware"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.ConnectAndMigrate(cfg.DBPath, cfg.AdminEmail, cfg.AdminPassword)
	if err != nil {
		log.Fatalf("failed to initialize sqlite database: %v", err)
	}
	defer db.Close()

	_ = os.MkdirAll(cfg.UploadDir, 0o755)
	mailer := service.NewMailerFromEnv()

	// New SQLite-backed handlers
	authHandler := handler.NewAuthHandler(db, cfg.JWTSecret)
	publicHandler := handler.NewPublicHandler(db, mailer, cfg.UploadDir, cfg.AdminNotifyEmail)
	delegateHandler := handler.NewDelegateHandler(db)
	opsHandler := handler.NewOpsHandler(db)
	adminHandler := handler.NewAdminSQLiteHandler(db, mailer, cfg.UploadDir)

	// Legacy CSV/JSON handlers preserved for backward compatibility
	legacyCSVPath := filepath.Join(filepath.Dir(cfg.DBPath), "registrations.csv")
	legacyCMSPath := filepath.Join(filepath.Dir(cfg.DBPath), "cms_content.json")
	legacyStorage, err := service.NewCSVStorage(legacyCSVPath, cfg.WebhookURL)
	if err != nil {
		log.Fatalf("failed to initialize legacy storage: %v", err)
	}
	legacyCMSStore, err := service.NewCMSStore(legacyCMSPath)
	if err != nil {
		log.Fatalf("failed to initialize legacy cms store: %v", err)
	}
	legacyRegHandler := handler.NewRegistrationHandler(legacyStorage, mailer, cfg.AdminNotifyEmail, cfg.CMSAdminToken)
	legacyCMSHandler := handler.NewCMSHandler(legacyCMSStore, cfg.CMSAdminToken)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"service":"AYGD Summit 2027 API","status":"running","db":"sqlite-wal"}`))
	})

	// Static uploads serving
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(cfg.UploadDir))))

	// Public API
	mux.HandleFunc("GET /api/health", publicHandler.Health)
	mux.HandleFunc("GET /api/public/cms", publicHandler.GetCMS)
	mux.HandleFunc("POST /api/public/register", publicHandler.RegisterDelegate)
	mux.HandleFunc("POST /api/public/waitlist", publicHandler.SubmitWaitlist)
	mux.HandleFunc("POST /api/public/partner", publicHandler.SubmitPartner)

	// Auth & Delegate Portal
	mux.HandleFunc("POST /api/auth/login", authHandler.Login)
	mux.HandleFunc("GET /api/delegate/me", middleware.RequireRole(cfg.JWTSecret, "delegate", "admin")(delegateHandler.Me))
	mux.HandleFunc("GET /api/delegate/ticket/qr", middleware.RequireRole(cfg.JWTSecret, "delegate", "admin")(delegateHandler.TicketQR))

	// Event Operations / Scanner
	mux.HandleFunc("POST /api/ops/scan", middleware.RequireRole(cfg.JWTSecret, "scanner", "admin")(opsHandler.Scan))

	// Admin & Panelist CMS
	mux.HandleFunc("GET /api/admin/delegates", middleware.RequireRole(cfg.JWTSecret, "admin", "panelist")(adminHandler.ListDelegates))
	mux.HandleFunc("PUT /api/admin/delegates/{id}/status", middleware.RequireRole(cfg.JWTSecret, "admin")(adminHandler.UpdateDelegateStatus))
	mux.HandleFunc("POST /api/admin/delegates/{id}/evaluate", middleware.RequireRole(cfg.JWTSecret, "admin", "panelist")(adminHandler.EvaluateDelegate))
	mux.HandleFunc("GET /api/admin/cms", middleware.RequireRole(cfg.JWTSecret, "admin")(adminHandler.ListCMS))
	mux.HandleFunc("POST /api/admin/cms", middleware.RequireRole(cfg.JWTSecret, "admin")(adminHandler.CreateCMS))
	mux.HandleFunc("PUT /api/admin/cms", middleware.RequireRole(cfg.JWTSecret, "admin")(adminHandler.UpdateCMS))
	mux.HandleFunc("DELETE /api/admin/cms", middleware.RequireRole(cfg.JWTSecret, "admin")(adminHandler.DeleteCMS))
	mux.HandleFunc("POST /api/admin/upload", middleware.RequireRole(cfg.JWTSecret, "admin")(adminHandler.UploadAsset))

	// Legacy v1 endpoints (preserved for existing frontend compatibility)
	mux.HandleFunc("GET /api/v1/health", legacyRegHandler.Health)
	mux.HandleFunc("POST /api/v1/registrations/delegate", legacyRegHandler.RegisterDelegate)
	mux.HandleFunc("POST /api/v1/registrations/partner", legacyRegHandler.RegisterPartner)
	mux.HandleFunc("GET /api/v1/registrations/status", legacyRegHandler.GetRegistrationStatus)
	mux.HandleFunc("GET /api/v1/cms/content", legacyCMSHandler.GetContent)
	mux.HandleFunc("PUT /api/v1/cms/content", legacyCMSHandler.UpdateContent)
	mux.HandleFunc("GET /api/v1/admin/registrations", legacyRegHandler.ListRegistrations)
	mux.HandleFunc("POST /api/v1/admin/checkin", legacyRegHandler.CheckIn)
	mux.HandleFunc("POST /api/v1/admin/status", legacyRegHandler.UpdateSelectionStatus)

	wrapped := middleware.CORS(cfg.AllowedOrigins, middleware.RateLimit(60, time.Minute, mux))

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      wrapped,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("AYGD Summit 2027 API (SQLite WAL) listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
