package service

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/pp-kammi/aygd-summit-2027/backend/internal/model"
)

var ErrNotFound = errors.New("registration not found")

// Storage defines a modular persistence interface for registrations.
type Storage interface {
	SaveDelegate(d model.DelegateRegistration) error
	SavePartner(p model.PartnerRegistration) error
	ListRegistrations() ([]model.RegistrationRecord, error)
	CheckIn(id string) (*model.RegistrationRecord, error)
	UpdateSelectionStatus(id, status string) (*model.RegistrationRecord, error)
	GetRegistrationByIDAndEmail(id, email string) (*model.RegistrationRecord, error)
}

// CSVStorage persists registrations to a local CSV file and optionally forwards to a webhook.
type CSVStorage struct {
	mu           sync.Mutex
	filePath     string
	checkinPath  string
	statusesPath string
	webhookURL   string
	httpClient   *http.Client
}

func NewCSVStorage(filePath, webhookURL string) (*CSVStorage, error) {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	return &CSVStorage{
		filePath:     filePath,
		checkinPath:  filepath.Join(dir, "checkins.json"),
		statusesPath: filepath.Join(dir, "statuses.json"),
		webhookURL:   webhookURL,
		httpClient:   &http.Client{Timeout: 5 * time.Second},
	}, nil
}

func (s *CSVStorage) SaveDelegate(d model.DelegateRegistration) error {
	row := []string{
		"delegate", d.ID, d.CreatedAt.Format(time.RFC3339),
		d.FullName, d.Email, d.WhatsApp, d.Country,
		d.Institution, d.FundingTrack, d.Commission, d.DocumentURL,
		d.DateOfBirth, d.MotivationEssay, d.ProjectIdea, d.ReferenceContact,
	}
	if err := s.appendRow(row); err != nil {
		return err
	}
	s.forwardWebhook("delegate", d)
	return nil
}

func (s *CSVStorage) SavePartner(p model.PartnerRegistration) error {
	row := []string{
		"partner", p.ID, p.CreatedAt.Format(time.RFC3339),
		p.OrganizationName, p.Email, p.WhatsApp, p.ContactPerson,
		p.PartnershipTier, p.Notes, "", "",
	}
	if err := s.appendRow(row); err != nil {
		return err
	}
	s.forwardWebhook("partner", p)
	return nil
}

func (s *CSVStorage) appendRow(row []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.OpenFile(s.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if err := w.Write(row); err != nil {
		return err
	}
	w.Flush()
	return w.Error()
}

func (s *CSVStorage) forwardWebhook(kind string, payload any) {
	if s.webhookURL == "" {
		return
	}
	body, err := json.Marshal(map[string]any{
		"type": kind,
		"data": payload,
	})
	if err != nil {
		return
	}
	go func() {
		req, err := http.NewRequest(http.MethodPost, s.webhookURL, bytes.NewReader(body))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := s.httpClient.Do(req)
		if err == nil {
			resp.Body.Close()
		}
	}()
}

func (s *CSVStorage) ListRegistrations() ([]model.RegistrationRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readAllLocked()
}

func (s *CSVStorage) CheckIn(id string) (*model.RegistrationRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	targetID := strings.ToUpper(strings.TrimSpace(id))
	if targetID == "" {
		return nil, ErrNotFound
	}

	records, err := s.readAllLocked()
	if err != nil {
		return nil, err
	}

	checkins, err := s.readCheckinsLocked()
	if err != nil {
		return nil, err
	}

	for i := range records {
		if strings.ToUpper(records[i].ID) == targetID {
			if !records[i].CheckedIn {
				now := time.Now().UTC().Format(time.RFC3339)
				checkins[records[i].ID] = now
				if err := s.writeCheckinsLocked(checkins); err != nil {
					return nil, err
				}
				records[i].CheckedIn = true
				records[i].CheckedInAt = now
			}
			rec := records[i]
			return &rec, nil
		}
	}

	return nil, ErrNotFound
}

func (s *CSVStorage) readAllLocked() ([]model.RegistrationRecord, error) {
	f, err := os.Open(s.filePath)
	if errors.Is(err, os.ErrNotExist) {
		return []model.RegistrationRecord{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	checkins, err := s.readCheckinsLocked()
	if err != nil {
		return nil, err
	}
	statuses, err := s.readStatusesLocked()
	if err != nil {
		return nil, err
	}

	r := csv.NewReader(f)
	var out []model.RegistrationRecord
	for {
		row, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil || len(row) < 8 {
			continue
		}
		rec := model.RegistrationRecord{
			Type:              row[0],
			ID:                row[1],
			CreatedAt:         row[2],
			Name:              row[3],
			Email:             row[4],
			WhatsApp:          row[5],
			CountryOrContact:  row[6],
			InstitutionOrTier: row[7],
		}
		if len(row) > 8 {
			rec.FundingTrack = row[8]
		}
		if len(row) > 9 {
			rec.Commission = row[9]
		}
		if len(row) > 10 {
			rec.DocumentURL = row[10]
		}
		if len(row) > 11 {
			rec.DateOfBirth = row[11]
		}
		if len(row) > 12 {
			rec.MotivationEssay = row[12]
		}
		if len(row) > 13 {
			rec.ProjectIdea = row[13]
		}
		if len(row) > 14 {
			rec.ReferenceContact = row[14]
		}
		if st, ok := statuses[rec.ID]; ok && st != "" {
			rec.SelectionStatus = st
		} else {
			rec.SelectionStatus = "pending"
		}
		if ts, ok := checkins[rec.ID]; ok {
			rec.CheckedIn = true
			rec.CheckedInAt = ts
		}
		out = append(out, rec)
	}
	return out, nil
}

func (s *CSVStorage) readCheckinsLocked() (map[string]string, error) {
	data, err := os.ReadFile(s.checkinPath)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return map[string]string{}, nil
	}
	if m == nil {
		m = map[string]string{}
	}
	return m, nil
}

func (s *CSVStorage) writeCheckinsLocked(m map[string]string) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.checkinPath, data, 0o644)
}

func (s *CSVStorage) readStatusesLocked() (map[string]string, error) {
	data, err := os.ReadFile(s.statusesPath)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return map[string]string{}, nil
	}
	if m == nil {
		m = map[string]string{}
	}
	return m, nil
}

func (s *CSVStorage) writeStatusesLocked(m map[string]string) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.statusesPath, data, 0o644)
}

func (s *CSVStorage) UpdateSelectionStatus(id, status string) (*model.RegistrationRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	targetID := strings.ToUpper(strings.TrimSpace(id))
	if targetID == "" {
		return nil, ErrNotFound
	}

	records, err := s.readAllLocked()
	if err != nil {
		return nil, err
	}

	statuses, err := s.readStatusesLocked()
	if err != nil {
		return nil, err
	}

	for i := range records {
		if strings.ToUpper(records[i].ID) == targetID {
			statuses[records[i].ID] = status
			if err := s.writeStatusesLocked(statuses); err != nil {
				return nil, err
			}
			records[i].SelectionStatus = status
			rec := records[i]
			return &rec, nil
		}
	}
	return nil, ErrNotFound
}

func (s *CSVStorage) GetRegistrationByIDAndEmail(id, email string) (*model.RegistrationRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	targetID := strings.ToUpper(strings.TrimSpace(id))
	targetEmail := strings.ToLower(strings.TrimSpace(email))
	if targetID == "" || targetEmail == "" {
		return nil, ErrNotFound
	}

	records, err := s.readAllLocked()
	if err != nil {
		return nil, err
	}

	for i := range records {
		if strings.ToUpper(records[i].ID) == targetID && strings.ToLower(strings.TrimSpace(records[i].Email)) == targetEmail {
			rec := records[i]
			return &rec, nil
		}
	}
	return nil, ErrNotFound
}
