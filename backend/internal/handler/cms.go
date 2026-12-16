package handler

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/pp-kammi/aygd-summit-2027/backend/internal/model"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/service"
)

type CMSHandler struct {
	store      *service.CMSStore
	adminToken string
}

func NewCMSHandler(store *service.CMSStore, adminToken string) *CMSHandler {
	return &CMSHandler{store: store, adminToken: adminToken}
}

func (h *CMSHandler) GetContent(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.store.Get())
}

func (h *CMSHandler) UpdateContent(w http.ResponseWriter, r *http.Request) {
	if !h.isAuthorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Token admin CMS tidak valid."})
		return
	}

	var payload model.CMSContent
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}

	if strings.TrimSpace(payload.Hero.Title) == "" || strings.TrimSpace(payload.About.Title) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Judul Hero dan Tentang tidak boleh kosong."})
		return
	}

	if err := h.store.Update(payload); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan konten CMS."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Konten CMS berhasil diperbarui.",
		"data":    payload,
	})
}

func (h *CMSHandler) isAuthorized(r *http.Request) bool {
	if h.adminToken == "" {
		return false
	}
	auth := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if !strings.HasPrefix(auth, prefix) {
		return false
	}
	token := strings.TrimPrefix(auth, prefix)
	return subtle.ConstantTimeCompare([]byte(token), []byte(h.adminToken)) == 1
}
