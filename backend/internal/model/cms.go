package model

type StatItem struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type HeroContent struct {
	Dates       string `json:"dates"`
	Location    string `json:"location"`
	Title       string `json:"title"`
	Description string `json:"description"`
	TargetISO   string `json:"target_iso"`
}

type AboutContent struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type ContactContent struct {
	SecretariatEmail string `json:"secretariat_email"`
	PartnershipEmail string `json:"partnership_email"`
	Venue            string `json:"venue"`
}

type CMSContent struct {
	Hero    HeroContent    `json:"hero"`
	Stats   []StatItem     `json:"stats"`
	About   AboutContent   `json:"about"`
	Contact ContactContent `json:"contact"`
}
