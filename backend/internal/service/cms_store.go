package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"github.com/pp-kammi/aygd-summit-2027/backend/internal/model"
)

type CMSStore struct {
	mu       sync.RWMutex
	filePath string
	content  model.CMSContent
}

func NewCMSStore(filePath string) (*CMSStore, error) {
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return nil, err
	}

	store := &CMSStore{filePath: filePath}
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		store.content = defaultCMSContent()
		if err := store.saveToDisk(); err != nil {
			return nil, err
		}
		return store, nil
	}

	raw, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &store.content); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *CMSStore) Get() model.CMSContent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.content
}

func (s *CMSStore) Update(next model.CMSContent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.content = next
	return s.saveToDisk()
}

func (s *CMSStore) saveToDisk() error {
	data, err := json.MarshalIndent(s.content, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.filePath, data, 0o644)
}

func defaultCMSContent() model.CMSContent {
	return model.CMSContent{
		Hero: model.HeroContent{
			Dates:       "3–6 Juni 2027",
			Location:    "Lombok, Indonesia",
			Title:       "ASEAN Youth Geotourism & Diplomacy Summit 2027",
			Description: "Mempertemukan 200 pemimpin muda dari 11 negara ASEAN di Geopark Rinjani dan Mataram untuk merumuskan Lombok Youth Charter, aksi konservasi pesisir, dan kolaborasi geowisata berkelanjutan.",
			TargetISO:   "2027-06-03T08:00:00+08:00",
		},
		Stats: []model.StatItem{
			{Value: "200", Label: "Youth Delegates"},
			{Value: "11", Label: "ASEAN Nations"},
			{Value: "5", Label: "Thematic Commissions"},
			{Value: "4", Label: "Summit Days"},
		},
		About: model.AboutContent{
			Title:       "Diplomasi Pemuda ASEAN dari Kaki Gunung Rinjani",
			Description: "Digagas oleh Pengurus Pusat KAMMI, AYGD Summit 2027 mempertemukan 200 delegasi muda dari 11 negara ASEAN di Mataram dan Geopark Rinjani. Konferensi ini memadukan diplomasi lintas batas dengan aksi konservasi nyata di lapangan.",
		},
		Contact: model.ContactContent{
			SecretariatEmail: "info@aygdsummit.org",
			PartnershipEmail: "partnership@aygdsummit.org",
			Venue:            "Mataram & Geopark Rinjani, NTB",
		},
	}
}
