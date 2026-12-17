package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/middleware"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/service"
)

type AdminSQLiteHandler struct {
	db        *sql.DB
	mailer    *service.Mailer
	uploadDir string
}

func NewAdminSQLiteHandler(db *sql.DB, mailer *service.Mailer, uploadDir string) *AdminSQLiteHandler {
	return &AdminSQLiteHandler{db: db, mailer: mailer, uploadDir: uploadDir}
}

func (h *AdminSQLiteHandler) ListDelegates(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(
		`SELECT d.id, u.email, d.full_name, d.dob, d.nationality, d.institution, d.phone,
		        d.funding_type, d.commission, d.cv_path, d.passport_path, d.selection_status, d.created_at
		 FROM delegates d
		 INNER JOIN users u ON u.id = d.user_id
		 ORDER BY d.created_at DESC`,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memuat daftar delegasi."})
		return
	}
	defer rows.Close()

	var list []map[string]any
	for rows.Next() {
		var id, email, fullName, dob, nationality, institution, phone, fundingType, commission, cvPath, passportPath, status, createdAt string
		if err := rows.Scan(&id, &email, &fullName, &dob, &nationality, &institution, &phone, &fundingType, &commission, &cvPath, &passportPath, &status, &createdAt); err != nil {
			continue
		}
		list = append(list, map[string]any{
			"id":               id,
			"email":            email,
			"full_name":        fullName,
			"dob":              dob,
			"nationality":      nationality,
			"institution":      institution,
			"phone":            phone,
			"funding_type":     fundingType,
			"commission":       commission,
			"cv_path":          cvPath,
			"passport_path":    passportPath,
			"selection_status": status,
			"created_at":       createdAt,
		})
	}
	if list == nil {
		list = []map[string]any{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"total": len(list),
		"data":  list,
	})
}

func (h *AdminSQLiteHandler) UpdateDelegateStatus(w http.ResponseWriter, r *http.Request) {
	delegateID := r.PathValue("id")
	var req struct {
		Status string `json:"status"`
		LoAURL string `json:"loa_url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	switch status {
	case "pending", "accepted_full", "accepted_partial", "rejected":
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Status tidak valid (pending|accepted_full|accepted_partial|rejected)."})
		return
	}

	var fullName, email string
	err := h.db.QueryRow(
		`SELECT d.full_name, u.email FROM delegates d INNER JOIN users u ON u.id = d.user_id WHERE d.id = ?`,
		delegateID,
	).Scan(&fullName, &email)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Delegasi tidak ditemukan."})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memuat data delegasi."})
		return
	}

	if _, err := h.db.Exec(`UPDATE delegates SET selection_status = ? WHERE id = ?`, status, delegateID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui status seleksi."})
		return
	}

	var qrToken string
	if status == "accepted_full" || status == "accepted_partial" {
		paymentStatus := "unpaid"
		if status == "accepted_full" {
			paymentStatus = "waived"
		}
		qrToken = uuid.NewString()
		_, err = h.db.Exec(
			`INSERT INTO tickets (id, delegate_id, qr_token, payment_status, loa_url)
			 VALUES (?, ?, ?, ?, ?)
			 ON CONFLICT(delegate_id) DO UPDATE SET payment_status = excluded.payment_status, loa_url = CASE WHEN excluded.loa_url != '' THEN excluded.loa_url ELSE tickets.loa_url END`,
			uuid.NewString(), delegateID, qrToken, paymentStatus, req.LoAURL,
		)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menerbitkan tiket QR."})
			return
		}

		go h.mailer.SendConfirmation(
			email,
			"Selamat! Anda Lolos Seleksi AYGD Summit 2027",
			fmt.Sprintf("Halo %s,\n\nSelamat! Status seleksi Anda di AYGD Summit 2027 telah diperbarui menjadi: %s.\nSilakan masuk ke Dasbor Peserta untuk mengunduh E-Ticket QR dan Letter of Invitation (LoI/LoA).\n\nSalam,\nPanitia AYGD Summit 2027", fullName, status),
		)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":          "Status seleksi diperbarui.",
		"delegate_id":      delegateID,
		"selection_status": status,
		"qr_token":         qrToken,
	})
}

func (h *AdminSQLiteHandler) EvaluateDelegate(w http.ResponseWriter, r *http.Request) {
	delegateID := r.PathValue("id")
	panelistID, _ := r.Context().Value(middleware.UserIDKey).(string)

	var req struct {
		ScoreEssay   int    `json:"score_essay"`
		ScoreProject int    `json:"score_project"`
		Notes        string `json:"notes"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}

	evalID := uuid.NewString()
	_, err := h.db.Exec(
		`INSERT INTO evaluations (id, delegate_id, panelist_id, score_essay, score_project, notes) VALUES (?, ?, ?, ?, ?, ?)`,
		evalID, delegateID, panelistID, req.ScoreEssay, req.ScoreProject, req.Notes,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan evaluasi."})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"message":       "Evaluasi berhasil disimpan.",
		"evaluation_id": evalID,
	})
}

func (h *AdminSQLiteHandler) ListCMS(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(
		`SELECT id, category, tier_or_day, title_id, title_en, content_id, content_en, image_url, file_url, sort_order, is_published, updated_at
		 FROM cms_items ORDER BY category ASC, sort_order ASC, updated_at DESC`,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memuat item CMS."})
		return
	}
	defer rows.Close()

	var items []map[string]any
	for rows.Next() {
		var id, cat, tier, tID, tEN, cID, cEN, img, file, updatedAt string
		var sortOrder, isPub int
		if err := rows.Scan(&id, &cat, &tier, &tID, &tEN, &cID, &cEN, &img, &file, &sortOrder, &isPub, &updatedAt); err != nil {
			continue
		}
		items = append(items, map[string]any{
			"id":           id,
			"category":     cat,
			"tier_or_day":  tier,
			"title_id":     tID,
			"title_en":     tEN,
			"content_id":   cID,
			"content_en":   cEN,
			"image_url":    img,
			"file_url":     file,
			"sort_order":   sortOrder,
			"is_published": isPub == 1,
			"updated_at":   updatedAt,
		})
	}
	if items == nil {
		items = []map[string]any{}
	}

	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (h *AdminSQLiteHandler) CreateCMS(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Category    string `json:"category"`
		TierOrDay   string `json:"tier_or_day"`
		TitleID     string `json:"title_id"`
		TitleEN     string `json:"title_en"`
		ContentID   string `json:"content_id"`
		ContentEN   string `json:"content_en"`
		ImageURL    string `json:"image_url"`
		FileURL     string `json:"file_url"`
		SortOrder   int    `json:"sort_order"`
		IsPublished bool   `json:"is_published"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}

	id := uuid.NewString()
	pub := 0
	if req.IsPublished {
		pub = 1
	}
	_, err := h.db.Exec(
		`INSERT INTO cms_items (id, category, tier_or_day, title_id, title_en, content_id, content_en, image_url, file_url, sort_order, is_published, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, req.Category, req.TierOrDay, req.TitleID, req.TitleEN, req.ContentID, req.ContentEN, req.ImageURL, req.FileURL, req.SortOrder, pub, time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal membuat item CMS."})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"message": "Item CMS dibuat.", "id": id})
}

func (h *AdminSQLiteHandler) UpdateCMS(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID          string `json:"id"`
		Category    string `json:"category"`
		TierOrDay   string `json:"tier_or_day"`
		TitleID     string `json:"title_id"`
		TitleEN     string `json:"title_en"`
		ContentID   string `json:"content_id"`
		ContentEN   string `json:"content_en"`
		ImageURL    string `json:"image_url"`
		FileURL     string `json:"file_url"`
		SortOrder   int    `json:"sort_order"`
		IsPublished bool   `json:"is_published"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}
	if req.ID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID item CMS wajib diisi."})
		return
	}

	pub := 0
	if req.IsPublished {
		pub = 1
	}
	_, err := h.db.Exec(
		`UPDATE cms_items SET category=?, tier_or_day=?, title_id=?, title_en=?, content_id=?, content_en=?, image_url=?, file_url=?, sort_order=?, is_published=?, updated_at=? WHERE id=?`,
		req.Category, req.TierOrDay, req.TitleID, req.TitleEN, req.ContentID, req.ContentEN, req.ImageURL, req.FileURL, req.SortOrder, pub, time.Now().UTC().Format(time.RFC3339), req.ID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui item CMS."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "Item CMS diperbarui."})
}

func (h *AdminSQLiteHandler) DeleteCMS(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Parameter id wajib diisi."})
		return
	}
	if _, err := h.db.Exec(`DELETE FROM cms_items WHERE id = ?`, id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menghapus item CMS."})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Item CMS dihapus."})
}

func (h *AdminSQLiteHandler) UploadAsset(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(6 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format upload tidak valid."})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Field 'file' wajib diisi."})
		return
	}
	defer file.Close()

	urlPath, err := saveValidatedFile(file, header, h.uploadDir, "cms")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"message": "Aset berhasil diunggah.",
		"url":     urlPath,
	})
}
