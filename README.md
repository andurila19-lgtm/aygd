# ASEAN Youth Geotourism & Diplomacy Summit (AYGD) 2027

Aplikasi web siap produksi untuk **AYGD Summit 2027** (3–6 Juni 2027, Lombok, Indonesia) menggunakan **Astro + Tailwind CSS** untuk frontend dan **Golang** (`net/http` standar) untuk backend REST API.

## Struktur Folder

```text
.
├── frontend/
│   ├── public/images/          # Aset gambar (rinjani-hero.webp, logo SVG, favicon, og-cover)
│   ├── src/
│   │   ├── components/         # Navbar, HeroSection, ScheduleTabs, RegistrationForms, FaqAccordion, Footer
│   │   ├── data/eventData.ts   # Data terstruktur jadwal, 5 komisi, charter, sponsorship, FAQ
│   │   ├── layouts/BaseLayout.astro
│   │   ├── pages/index.astro
│   │   └── styles/global.css
│   ├── astro.config.mjs
│   └── package.json
└── backend/
    ├── cmd/server/main.go      # Entrypoint HTTP server
    ├── internal/
    │   ├── handler/            # Handler & validasi registrasi + health check
    │   ├── middleware/         # CORS & rate limiting per IP
    │   ├── model/              # Struct DelegateRegistration & PartnerRegistration
    │   └── service/            # Storage (CSV + Webhook) & Mailer (SMTP)
    ├── .env.example
    └── go.mod
```

## Environment Variables

### Frontend (`frontend/.env`)
- `PUBLIC_API_URL`: Base URL backend API (default: `http://localhost:8080`).

### Backend (`backend/.env` — salin dari `backend/.env.example`)
- `PORT`: Port HTTP server (default: `8080`).
- `ALLOWED_ORIGINS`: Daftar origin yang diizinkan oleh CORS, dipisahkan koma (contoh: `http://localhost:4321,https://aygdsummit.org`).
- `DB_PATH`: Lokasi file CSV penyimpanan registrasi (default: `./data/registrations.csv`).
- `WEBHOOK_URL`: (Opsional) URL Google Apps Script / webhook untuk meneruskan data registrasi.
- `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `SMTP_FROM`: Konfigurasi SMTP untuk email konfirmasi otomatis.

## Cara Menjalankan Secara Lokal

### 1. Backend (Golang)
```bash
cd backend
cp .env.example .env
go run ./cmd/server
```

### 2. Frontend (Astro)
```bash
cd frontend
npm install
npm run dev
```
Aplikasi frontend berjalan di `http://localhost:4321` dan terhubung ke backend di `http://localhost:8080`.

## Panduan Mengganti Aset Logo Resmi
Seluruh aset logo saat ini berupa placeholder SVG bersih di `frontend/public/images/`:
- `logo-aygd.svg` — Logo resmi AYGD Summit 2027
- `logo-kammi.svg` — Logo resmi PP KAMMI
- `favicon.svg` — Favicon situs
- `og-cover.svg` — Gambar Open Graph (1200×630)

Untuk mengganti dengan aset final, timpa file-file tersebut dengan nama yang sama (atau perbarui path-nya di `BaseLayout.astro`, `Navbar.astro`, dan `Footer.astro`).
