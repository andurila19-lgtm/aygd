package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type PublicHandler struct {
	db               *sql.DB
	mailer           *service.Mailer
	uploadDir        string
	adminNotifyEmail string
}

func NewPublicHandler(db *sql.DB, mailer *service.Mailer, uploadDir, adminNotifyEmail string) *PublicHandler {
	_ = os.MkdirAll(uploadDir, 0o755)
	return &PublicHandler{
		db:               db,
		mailer:           mailer,
		uploadDir:        uploadDir,
		adminNotifyEmail: adminNotifyEmail,
	}
}

func (h *PublicHandler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.db.Ping(); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "error",
			"db":     "disconnected",
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "aygd-summit-2027-api",
		"db":      "sqlite-wal",
	})
}

func (h *PublicHandler) GetCMS(w http.ResponseWriter, r *http.Request) {
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	lang := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("lang")))
	if lang != "en" {
		lang = "id"
	}

	query := `SELECT id, category, tier_or_day, title_id, title_en, content_id, content_en, image_url, file_url, sort_order, updated_at FROM cms_items WHERE is_published = 1`
	var args []any
	if category != "" {
		query += ` AND category = ?`
		args = append(args, category)
	}
	query += ` ORDER BY sort_order ASC, updated_at DESC`

	rows, err := h.db.Query(query, args...)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memuat konten CMS."})
		return
	}
	defer rows.Close()

	var items []map[string]any
	for rows.Next() {
		var id, cat, tierOrDay, titleID, titleEN, contentID, contentEN, imageURL, fileURL, updatedAt string
		var sortOrder int
		if err := rows.Scan(&id, &cat, &tierOrDay, &titleID, &titleEN, &contentID, &contentEN, &imageURL, &fileURL, &sortOrder, &updatedAt); err != nil {
			continue
		}
		title := titleID
		content := contentID
		if lang == "en" {
			if titleEN != "" {
				title = titleEN
			}
			if contentEN != "" {
				content = contentEN
			}
		}
		items = append(items, map[string]any{
			"id":          id,
			"category":    cat,
			"tier_or_day": tierOrDay,
			"title":       title,
			"content":     content,
			"image_url":   imageURL,
			"file_url":    fileURL,
			"sort_order":  sortOrder,
			"updated_at":  updatedAt,
		})
	}
	if items == nil {
		items = []map[string]any{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"lang": lang,
		"data": items,
	})
}

func (h *PublicHandler) RegisterDelegate(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(12 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format multipart/form-data tidak valid atau ukuran melebihi batas."})
		return
	}

	fullName := strings.TrimSpace(r.FormValue("full_name"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")
	dob := strings.TrimSpace(r.FormValue("dob"))
	nationality := strings.TrimSpace(r.FormValue("nationality"))
	institution := strings.TrimSpace(r.FormValue("institution"))
	phone := strings.TrimSpace(r.FormValue("phone"))
	fundingType := strings.TrimSpace(r.FormValue("funding_type"))
	commission := strings.TrimSpace(r.FormValue("commission"))
	motivation := strings.TrimSpace(r.FormValue("motivation_essay"))
	projectIdea := strings.TrimSpace(r.FormValue("project_idea"))
	consent := r.FormValue("consent_agreed") == "true" || r.FormValue("consent_agreed") == "1"

	if fullName == "" || email == "" || dob == "" || nationality == "" || institution == "" || phone == "" || motivation == "" || projectIdea == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Semua kolom wajib harus diisi."})
		return
	}
	if fundingType != "fully_funded" && fundingType != "partially_funded" {
		fundingType = "partially_funded"
	}
	if !consent {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Anda harus menyetujui kebijakan privasi dan kode etik."})
		return
	}
	if password == "" {
		password = uuid.NewString()[:12]
	}

	cvPath, err := h.saveUploadedFile(r, "cv", "cv")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	passportPath, err := h.saveUploadedFile(r, "passport", "passport")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memproses akun."})
		return
	}

	userID := uuid.NewString()
	delegateID := generateID("DEL")

	tx, err := h.db.Begin()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memulai transaksi database."})
		return
	}
	defer tx.Rollback()

	if _, err := tx.Exec(
		`INSERT INTO users (id, email, password_hash, role) VALUES (?, ?, ?, 'delegate')`,
		userID, email, string(hash),
	); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "Email sudah terdaftar."})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan akun pengguna."})
		return
	}

	if _, err := tx.Exec(
		`INSERT INTO delegates (id, user_id, full_name, dob, nationality, institution, phone, funding_type, commission, motivation_essay, project_idea, cv_path, passport_path, consent_agreed)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)`,
		delegateID, userID, fullName, dob, nationality, institution, phone, fundingType, commission, motivation, projectIdea, cvPath, passportPath,
	); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan data delegasi."})
		return
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyelesaikan pendaftaran."})
		return
	}

	go h.mailer.SendConfirmation(
		email,
		"Konfirmasi Pendaftaran Delegasi — AYGD Summit 2027",
		fmt.Sprintf("Halo %s,\n\nTerima kasih telah mendaftar AYGD Summit 2027 (ID: %s).\nAnda dapat masuk ke Dasbor Peserta menggunakan email ini.\n\nSalam,\nPanitia AYGD Summit 2027", fullName, delegateID),
	)

	writeJSON(w, http.StatusCreated, map[string]any{
		"message":     "Pendaftaran delegasi berhasil diterima.",
		"delegate_id": delegateID,
	})
}

func (h *PublicHandler) saveUploadedFile(r *http.Request, fieldName, prefix string) (string, error) {
	file, header, err := r.FormFile(fieldName)
	if err == http.ErrMissingFile {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("gagal membaca berkas %s", fieldName)
	}
	defer file.Close()

	return saveValidatedFile(file, header, h.uploadDir, prefix)
}

func saveValidatedFile(file multipart.File, header *multipart.FileHeader, uploadDir, prefix string) (string, error) {
	const maxSize = 5 << 20 // 5MB
	if header.Size > maxSize {
		return "", fmt.Errorf("ukuran berkas %s melebihi 5MB", header.Filename)
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".pdf", ".jpg", ".jpeg", ".png":
	default:
		return "", fmt.Errorf("ekstensi berkas %s tidak didukung (hanya PDF, JPG, PNG)", ext)
	}

	filename := fmt.Sprintf("%s-%s%s", prefix, uuid.NewString(), ext)
	destPath := filepath.Join(uploadDir, filename)

	dst, err := os.Create(destPath)
	if err != nil {
		return "", fmt.Errorf("gagal menyimpan berkas")
	}
	defer dst.Close()

	if _, err := io.Copy(dst, io.LimitReader(file, maxSize+1)); err != nil {
		return "", fmt.Errorf("gagal menulis berkas")
	}

	return "/uploads/" + filename, nil
}

func (h *PublicHandler) SubmitWaitlist(w http.ResponseWriter, r *http.Request) {
	h.saveInquiry(w, r, "waitlist")
}

func (h *PublicHandler) SubmitPartner(w http.ResponseWriter, r *http.Request) {
	h.saveInquiry(w, r, "partner")
}

func (h *PublicHandler) saveInquiry(w http.ResponseWriter, r *http.Request, kind string) {
	var req struct {
		Name         string `json:"name"`
		Email        string `json:"email"`
		Organization string `json:"organization"`
		Country      string `json:"country"`
		Subject      string `json:"subject"`
		Message      string `json:"message"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Email wajib diisi."})
		return
	}

	id := uuid.NewString()
	_, err := h.db.Exec(
		`INSERT INTO inquiries_and_waitlist (id, type, name, email, organization, country, subject, message) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		id, kind, req.Name, email, req.Organization, req.Country, req.Subject, req.Message,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan data."})
		return
	}

	if h.adminNotifyEmail != "" {
		go h.mailer.SendConfirmation(
			h.adminNotifyEmail,
			fmt.Sprintf("AYGD Summit 2027 — %s Baru (%s)", strings.ToUpper(kind), email),
			fmt.Sprintf("Tipe: %s\nNama: %s\nEmail: %s\nOrganisasi: %s\nNegara: %s\nSubjek: %s\nPesan: %s",
				kind, req.Name, email, req.Organization, req.Country, req.Subject, req.Message),
		)
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message": "Data berhasil dikirim.",
		"id":      id,
	})
}
