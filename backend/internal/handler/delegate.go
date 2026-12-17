package handler

import (
	"database/sql"
	"net/http"

	"github.com/pp-kammi/aygd-summit-2027/backend/internal/middleware"
	qrcode "github.com/skip2/go-qrcode"
)

type DelegateHandler struct {
	db *sql.DB
}

func NewDelegateHandler(db *sql.DB) *DelegateHandler {
	return &DelegateHandler{db: db}
}

func (h *DelegateHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)

	var delID, fullName, dob, nationality, institution, phone, fundingType, commission, selectionStatus, createdAt string
	err := h.db.QueryRow(
		`SELECT id, full_name, dob, nationality, institution, phone, funding_type, commission, selection_status, created_at
		 FROM delegates WHERE user_id = ?`, userID,
	).Scan(&delID, &fullName, &dob, &nationality, &institution, &phone, &fundingType, &commission, &selectionStatus, &createdAt)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Profil delegasi tidak ditemukan."})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memuat profil delegasi."})
		return
	}

	var ticketID, qrToken, paymentStatus, loaURL string
	var checkedInArrival, checkedInMangrove int
	var ticket map[string]any
	err = h.db.QueryRow(
		`SELECT id, qr_token, payment_status, loa_url, checked_in_arrival, checked_in_mangrove FROM tickets WHERE delegate_id = ?`,
		delID,
	).Scan(&ticketID, &qrToken, &paymentStatus, &loaURL, &checkedInArrival, &checkedInMangrove)
	if err == nil {
		ticket = map[string]any{
			"id":                  ticketID,
			"qr_token":            qrToken,
			"payment_status":      paymentStatus,
			"loa_url":             loaURL,
			"checked_in_arrival":  checkedInArrival == 1,
			"checked_in_mangrove": checkedInMangrove == 1,
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"delegate": map[string]any{
			"id":               delID,
			"full_name":        fullName,
			"dob":              dob,
			"nationality":      nationality,
			"institution":      institution,
			"phone":            phone,
			"funding_type":     fundingType,
			"commission":       commission,
			"selection_status": selectionStatus,
			"created_at":       createdAt,
		},
		"ticket": ticket,
	})
}

func (h *DelegateHandler) TicketQR(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(string)

	var qrToken string
	err := h.db.QueryRow(
		`SELECT t.qr_token FROM tickets t
		 INNER JOIN delegates d ON d.id = t.delegate_id
		 WHERE d.user_id = ?`, userID,
	).Scan(&qrToken)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Tiket QR belum diterbitkan untuk akun Anda."})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memuat tiket QR."})
		return
	}

	png, err := qrcode.Encode(qrToken, qrcode.Medium, 256)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal membuat gambar QR."})
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(png)
}
