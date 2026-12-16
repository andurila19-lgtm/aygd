package model

import "time"

type DelegateRegistration struct {
	ID           string    `json:"id"`
	FullName     string    `json:"full_name"`
	Email        string    `json:"email"`
	WhatsApp     string    `json:"whatsapp"`
	Country      string    `json:"country"`
	Institution  string    `json:"institution"`
	FundingTrack string    `json:"funding_track"`
	Commission   string    `json:"commission"`
	DocumentURL  string    `json:"document_url"`
	WebsiteURL   string    `json:"website_url,omitempty"` // Honeypot field
	CreatedAt    time.Time `json:"created_at"`
}

type PartnerRegistration struct {
	ID               string    `json:"id"`
	OrganizationName string    `json:"organization_name"`
	ContactPerson    string    `json:"contact_person"`
	Email            string    `json:"email"`
	WhatsApp         string    `json:"whatsapp"`
	PartnershipTier  string    `json:"partnership_tier"`
	Notes            string    `json:"notes"`
	WebsiteURL       string    `json:"website_url,omitempty"` // Honeypot field
	CreatedAt        time.Time `json:"created_at"`
}

type RegistrationRecord struct {
	ID                string `json:"id"`
	Type              string `json:"type"`
	CreatedAt         string `json:"created_at"`
	Name              string `json:"name"`
	Email             string `json:"email"`
	WhatsApp          string `json:"whatsapp"`
	CountryOrContact  string `json:"country_or_contact"`
	InstitutionOrTier string `json:"institution_or_tier"`
	FundingTrack      string `json:"funding_track,omitempty"`
	Commission        string `json:"commission,omitempty"`
	DocumentURL       string `json:"document_url,omitempty"`
	CheckedIn         bool   `json:"checked_in"`
	CheckedInAt       string `json:"checked_in_at,omitempty"`
}
