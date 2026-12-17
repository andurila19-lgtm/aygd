package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

type OpsHandler struct {
	db *sql.DB
}

func NewOpsHandler(db *sql.DB) *OpsHandler {
	return &OpsHandler{db: db}
}

func (h *OpsHandler) Scan(w http.ResponseWriter, r *http.Request) {
	var req struct {
		QRToken    string `json:"qr_token"`
		Checkpoint string `json:"checkpoint"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}

	token := strings.TrimSpace(req.QRToken)
	checkpoint := strings.ToLower(strings.TrimSpace(req.Checkpoint))
	if token == "" || (checkpoint != "arrival" && checkpoint != "mangrove") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "qr_token dan checkpoint (arrival|mangrove) wajib diisi."})
		return
	}

	var ticketID, delegateID, fullName, nationality, institution, commission, fundingType string
	var arrivalDone, mangroveDone int
	err := h.db.QueryRow(
		`SELECT t.id, t.delegate_id, t.checked_in_arrival, t.checked_in_mangrove,
		        d.full_name, d.nationality, d.institution, d.commission, d.funding_type
		 FROM tickets t
		 INNER JOIN delegates d ON d.id = t.delegate_id
		 WHERE t.qr_token = ?`, token,
	).Scan(&ticketID, &delegateID, &arrivalDone, &mangroveDone, &fullName, &nationality, &institution, &commission, &fundingType)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "QR Token tidak valid atau tidak ditemukan."})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memvalidasi QR Token."})
		return
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if checkpoint == "arrival" {
		if arrivalDone == 1 {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "Delegasi sudah melakukan check-in di titik arrival."})
			return
		}
		if _, err := h.db.Exec(`UPDATE tickets SET checked_in_arrival = 1, checked_in_arrival_at = ? WHERE id = ?`, now, ticketID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mencatat check-in arrival."})
			return
		}
	} else {
		if mangroveDone == 1 {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "Delegasi sudah melakukan check-in di titik mangrove."})
			return
		}
		if _, err := h.db.Exec(`UPDATE tickets SET checked_in_mangrove = 1, checked_in_mangrove_at = ? WHERE id = ?`, now, ticketID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal mencatat check-in mangrove."})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message":     "Check-in berhasil.",
		"checkpoint":  checkpoint,
		"checked_at":  now,
		"delegate_id": delegateID,
		"delegate": map[string]string{
			"full_name":    fullName,
			"nationality":  nationality,
			"institution":  institution,
			"commission":   commission,
			"funding_type": fundingType,
		},
	})
}
