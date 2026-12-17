package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func ConnectAndMigrate(dbPath, adminEmail, adminPassword string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if _, err := db.Exec(`PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON;`); err != nil {
		return nil, fmt.Errorf("set pragmas: %w", err)
	}

	schema := `
CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	email TEXT UNIQUE NOT NULL,
	password_hash TEXT NOT NULL,
	role TEXT NOT NULL CHECK(role IN ('admin', 'panelist', 'delegate', 'scanner')),
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS delegates (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL,
	full_name TEXT NOT NULL,
	dob TEXT NOT NULL,
	nationality TEXT NOT NULL,
	institution TEXT NOT NULL,
	phone TEXT NOT NULL,
	funding_type TEXT NOT NULL CHECK(funding_type IN ('fully_funded', 'partially_funded')),
	commission TEXT NOT NULL,
	motivation_essay TEXT NOT NULL,
	project_idea TEXT NOT NULL,
	cv_path TEXT DEFAULT '',
	passport_path TEXT DEFAULT '',
	consent_agreed INTEGER NOT NULL DEFAULT 0,
	selection_status TEXT NOT NULL DEFAULT 'pending' CHECK(selection_status IN ('pending', 'accepted_full', 'accepted_partial', 'rejected')),
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS evaluations (
	id TEXT PRIMARY KEY,
	delegate_id TEXT NOT NULL,
	panelist_id TEXT NOT NULL,
	score_essay INTEGER NOT NULL DEFAULT 0,
	score_project INTEGER NOT NULL DEFAULT 0,
	notes TEXT DEFAULT '',
	evaluated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY(delegate_id) REFERENCES delegates(id) ON DELETE CASCADE,
	FOREIGN KEY(panelist_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS tickets (
	id TEXT PRIMARY KEY,
	delegate_id TEXT UNIQUE NOT NULL,
	qr_token TEXT UNIQUE NOT NULL,
	payment_status TEXT NOT NULL DEFAULT 'unpaid' CHECK(payment_status IN ('unpaid', 'paid', 'waived')),
	loa_url TEXT DEFAULT '',
	checked_in_arrival INTEGER NOT NULL DEFAULT 0,
	checked_in_arrival_at DATETIME,
	checked_in_mangrove INTEGER NOT NULL DEFAULT 0,
	checked_in_mangrove_at DATETIME,
	FOREIGN KEY(delegate_id) REFERENCES delegates(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS inquiries_and_waitlist (
	id TEXT PRIMARY KEY,
	type TEXT NOT NULL CHECK(type IN ('waitlist', 'contact', 'partner')),
	name TEXT DEFAULT '',
	email TEXT NOT NULL,
	organization TEXT DEFAULT '',
	country TEXT DEFAULT '',
	subject TEXT DEFAULT '',
	message TEXT DEFAULT '',
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS cms_items (
	id TEXT PRIMARY KEY,
	category TEXT NOT NULL CHECK(category IN ('news', 'schedule', 'speaker', 'partner')),
	tier_or_day TEXT DEFAULT '',
	title_id TEXT NOT NULL DEFAULT '',
	title_en TEXT NOT NULL DEFAULT '',
	content_id TEXT NOT NULL DEFAULT '',
	content_en TEXT NOT NULL DEFAULT '',
	image_url TEXT DEFAULT '',
	file_url TEXT DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 0,
	is_published INTEGER NOT NULL DEFAULT 1,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("migrate schema: %w", err)
	}

	if err := seedDefaultAdmin(db, adminEmail, adminPassword); err != nil {
		return nil, fmt.Errorf("seed default admin: %w", err)
	}

	return db, nil
}

func seedDefaultAdmin(db *sql.DB, email, password string) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count > 0 || email == "" || password == "" {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Exec(
		`INSERT INTO users (id, email, password_hash, role) VALUES (?, ?, ?, 'admin')`,
		uuid.NewString(), email, string(hash),
	)
	return err
}
