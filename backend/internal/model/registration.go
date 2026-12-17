package model

import "time"

type DelegateRegistration struct {
	ID               string    `json:"id"`
	FullName         string    `json:"full_name"`
	DateOfBirth      string    `json:"date_of_birth,omitempty"`
	Email            string    `json:"email"`
	WhatsApp         string    `json:"whatsapp"`
	Country          string    `json:"country"`
	Institution      string    `json:"institution"`
	FundingTrack     string    `json:"funding_track"`
	Commission       string    `json:"commission"`
	MotivationEssay  string    `json:"motivation_essay,omitempty"`
	ProjectIdea      string    `json:"project_idea,omitempty"`
	DocumentURL      string    `json:"document_url"`
	ReferenceContact string    `json:"reference_contact,omitempty"`
	ConsentAccepted  bool      `json:"consent_accepted"`
	WebsiteURL       string    `json:"website_url,omitempty"` // Honeypot field
	CreatedAt        time.Time `json:"created_at"`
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
	DateOfBirth       string `json:"date_of_birth,omitempty"`
	MotivationEssay   string `json:"motivation_essay,omitempty"`
	ProjectIdea       string `json:"project_idea,omitempty"`
	DocumentURL       string `json:"document_url,omitempty"`
	ReferenceContact  string `json:"reference_contact,omitempty"`
	SelectionStatus   string `json:"selection_status,omitempty"`
	CheckedIn         bool   `json:"checked_in"`
	CheckedInAt       string `json:"checked_in_at,omitempty"`
}
