package handler

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/pp-kammi/aygd-summit-2027/backend/internal/model"
	"github.com/pp-kammi/aygd-summit-2027/backend/internal/service"
)

var whatsappRegex = regexp.MustCompile(`^(\+[1-9][0-9]{7,14}|08[0-9]{7,12})$`)

type RegistrationHandler struct {
	storage          service.Storage
	mailer           *service.Mailer
	adminNotifyEmail string
	adminToken       string
}

func NewRegistrationHandler(storage service.Storage, mailer *service.Mailer, adminNotifyEmail, adminToken string) *RegistrationHandler {
	return &RegistrationHandler{
		storage:          storage,
		mailer:           mailer,
		adminNotifyEmail: adminNotifyEmail,
		adminToken:       adminToken,
	}
}

func (h *RegistrationHandler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "aygd-summit-2027-api",
	})
}

func (h *RegistrationHandler) RegisterDelegate(w http.ResponseWriter, r *http.Request) {
	var req model.DelegateRegistration
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}

	if strings.TrimSpace(req.WebsiteURL) != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Permintaan ditolak."})
		return
	}

	if err := validateDelegate(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	req.ID = generateID("DEL")
	req.CreatedAt = time.Now().UTC()

	if err := h.storage.SaveDelegate(req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan pendaftaran."})
		return
	}

	go h.mailer.SendConfirmation(
		req.Email,
		"Konfirmasi Pendaftaran Delegasi — AYGD Summit 2027",
		fmt.Sprintf("Halo %s,\n\nTerima kasih telah mendaftar sebagai delegasi AYGD Summit 2027 (ID: %s).\nTim kurasi kami akan meninjau berkas Anda.\n\nSalam,\nPanitia AYGD Summit 2027", req.FullName, req.ID),
	)
	if h.adminNotifyEmail != "" {
		htmlBody := fmt.Sprintf(`
<div style="font-family:sans-serif;max-width:600px;margin:auto;border:1px solid #e5e7eb;border-radius:12px;overflow:hidden;">
  <div style="background:#a8161f;color:#fbf4ea;padding:20px 24px;">
    <h2 style="margin:0;font-size:18px;">AYGD Summit 2027 — Pendaftaran Delegasi Baru</h2>
    <p style="margin:4px 0 0;font-size:13px;color:#f2b632;">ID Registrasi: %s</p>
  </div>
  <table style="width:100%%;border-collapse:collapse;font-size:14px;">
    <tr><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;font-weight:bold;width:140px;">Nama</td><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;">%s</td></tr>
    <tr><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;font-weight:bold;">Email</td><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;">%s</td></tr>
    <tr><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;font-weight:bold;">WhatsApp</td><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;">%s</td></tr>
    <tr><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;font-weight:bold;">Negara</td><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;">%s</td></tr>
    <tr><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;font-weight:bold;">Institusi</td><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;">%s</td></tr>
    <tr><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;font-weight:bold;">Pendanaan</td><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;">%s</td></tr>
    <tr><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;font-weight:bold;">Komisi</td><td style="padding:10px 24px;border-bottom:1px solid #f3f4f6;">%s</td></tr>
    <tr><td style="padding:10px 24px;font-weight:bold;">Berkas</td><td style="padding:10px 24px;"><a href="%s">%s</a></td></tr>
  </table>
</div>`, req.ID, req.FullName, req.Email, req.WhatsApp, req.Country, req.Institution, req.FundingTrack, req.Commission, req.DocumentURL, req.DocumentURL)
		go h.mailer.SendConfirmation(
			h.adminNotifyEmail,
			fmt.Sprintf("[AYGD 2027] Pendaftaran Delegasi Baru: %s (%s)", req.FullName, req.ID),
			htmlBody,
		)
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"id":      req.ID,
		"message": "Pendaftaran delegasi berhasil diterima. Silakan cek email Anda untuk konfirmasi.",
	})
}

func (h *RegistrationHandler) RegisterPartner(w http.ResponseWriter, r *http.Request) {
	var req model.PartnerRegistration
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}

	if strings.TrimSpace(req.WebsiteURL) != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Permintaan ditolak."})
		return
	}

	if err := validatePartner(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	req.ID = generateID("PRT")
	req.CreatedAt = time.Now().UTC()

	if err := h.storage.SavePartner(req); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal menyimpan pengajuan kemitraan."})
		return
	}

	go h.mailer.SendConfirmation(
		req.Email,
		"Konfirmasi Pengajuan Kemitraan — AYGD Summit 2027",
		fmt.Sprintf("Halo %s (%s),\n\nTerima kasih atas minat kemitraan untuk AYGD Summit 2027 (ID: %s).\nTim Partnership kami akan segera menghubungi Anda.\n\nSalam,\nPanitia AYGD Summit 2027", req.ContactPerson, req.OrganizationName, req.ID),
	)
	if h.adminNotifyEmail != "" {
		go h.mailer.SendConfirmation(
			h.adminNotifyEmail,
			fmt.Sprintf("[AYGD 2027] Pengajuan Kemitraan Baru: %s (%s)", req.OrganizationName, req.ID),
			fmt.Sprintf("ID: %s\nInstansi: %s\nPIC: %s\nEmail: %s\nWhatsApp: %s\nKategori: %s\nCatatan: %s\n",
				req.ID, req.OrganizationName, req.ContactPerson, req.Email, req.WhatsApp, req.PartnershipTier, req.Notes),
		)
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"id":      req.ID,
		"message": "Pengajuan kemitraan berhasil diterima. Tim kami akan segera menghubungi Anda.",
	})
}

func validateDelegate(d *model.DelegateRegistration) error {
	d.FullName = strings.TrimSpace(d.FullName)
	d.Email = strings.TrimSpace(d.Email)
	d.WhatsApp = strings.TrimSpace(d.WhatsApp)
	d.Country = strings.TrimSpace(d.Country)
	d.Institution = strings.TrimSpace(d.Institution)
	d.DocumentURL = strings.TrimSpace(d.DocumentURL)

	if d.FullName == "" || d.Country == "" || d.Institution == "" || d.FundingTrack == "" || d.Commission == "" {
		return fmt.Errorf("seluruh field wajib harus diisi")
	}
	if _, err := mail.ParseAddress(d.Email); err != nil {
		return fmt.Errorf("format email tidak valid")
	}
	if !whatsappRegex.MatchString(d.WhatsApp) {
		return fmt.Errorf("nomor WhatsApp harus diawali 08 atau kode negara (+62...), contoh: 081234567890")
	}
	u, err := url.ParseRequestURI(d.DocumentURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("tautan berkas CV/esai harus berupa URL http/https yang valid")
	}
	return nil
}

func validatePartner(p *model.PartnerRegistration) error {
	p.OrganizationName = strings.TrimSpace(p.OrganizationName)
	p.ContactPerson = strings.TrimSpace(p.ContactPerson)
	p.Email = strings.TrimSpace(p.Email)
	p.WhatsApp = strings.TrimSpace(p.WhatsApp)

	if p.OrganizationName == "" || p.ContactPerson == "" || p.PartnershipTier == "" {
		return fmt.Errorf("seluruh field wajib harus diisi")
	}
	if _, err := mail.ParseAddress(p.Email); err != nil {
		return fmt.Errorf("format email tidak valid")
	}
	if !whatsappRegex.MatchString(p.WhatsApp) {
		return fmt.Errorf("nomor WhatsApp harus diawali 08 atau kode negara (+62...), contoh: 081234567890")
	}
	return nil
}

func (h *RegistrationHandler) ListRegistrations(w http.ResponseWriter, r *http.Request) {
	if !h.isAuthorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Token admin tidak valid."})
		return
	}

	records, err := h.storage.ListRegistrations()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memuat data pendaftaran."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"total": len(records),
		"data":  records,
	})
}

func (h *RegistrationHandler) CheckIn(w http.ResponseWriter, r *http.Request) {
	if !h.isAuthorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Token admin tidak valid."})
		return
	}

	var payload struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}

	rec, err := h.storage.CheckIn(payload.ID)
	if errors.Is(err, service.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "ID Tiket tidak ditemukan."})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memproses check-in."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Check-in berhasil.",
		"data":    rec,
	})
}

func (h *RegistrationHandler) GetRegistrationStatus(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.URL.Query().Get("id"))
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	if id == "" || email == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ID registrasi dan email wajib diisi."})
		return
	}

	rec, err := h.storage.GetRegistrationByIDAndEmail(id, email)
	if errors.Is(err, service.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Data pendaftaran tidak ditemukan. Periksa kembali ID dan email Anda."})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memeriksa status pendaftaran."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": rec,
	})
}

func (h *RegistrationHandler) UpdateSelectionStatus(w http.ResponseWriter, r *http.Request) {
	if !h.isAuthorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Token admin tidak valid."})
		return
	}

	var payload struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Payload JSON tidak valid."})
		return
	}

	status := strings.ToLower(strings.TrimSpace(payload.Status))
	switch status {
	case "pending", "reviewed", "accepted", "waitlisted", "rejected":
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Status seleksi tidak valid."})
		return
	}

	rec, err := h.storage.UpdateSelectionStatus(payload.ID, status)
	if errors.Is(err, service.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "ID pendaftaran tidak ditemukan."})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Gagal memperbarui status seleksi."})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Status seleksi berhasil diperbarui.",
		"data":    rec,
	})
}

func (h *RegistrationHandler) isAuthorized(r *http.Request) bool {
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

func generateID(prefix string) string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s-%s", prefix, strings.ToUpper(hex.EncodeToString(b)))
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
