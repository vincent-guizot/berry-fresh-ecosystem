# 🍓 Berry Fresh Articles (Knowledge & Cold-Chain Research Hub)

Pusat riset sains rantai dingin, edukasi nutrisi buah berry, dan artikel agrikultur berkelanjutan dalam ekosistem Berry Fresh.

---

## 🏛 Komponen & Keputusan Basis Data
1. **`server/`:** Node.js Express 4.21 REST API modular (`src/modules/{articles,categories}`) dengan basis data **MongoDB / Mongoose** (`MONGODB_URI`) dan fallback in-memory otomatis saat MongoDB belum aktif di lingkungan dev. Tersedia variabel opsional `CORE_API_URL` untuk integrasi lintas layanan dengan Berry Fresh Core (`localhost:8080`).
2. **`ui/`:** Aplikasi web pembaca artikel berbasis Vite, React, dan Material UI (MUI v6).

---

## ⚙️ Environment Variables
File `.env` lokal sudah disiapkan (di-ignore oleh `.gitignore`). Template tersedia di:
- `server/.env.example` (`PORT`, `NODE_ENV`, `MONGODB_URI`, `CORE_API_URL`, `CORS_ALLOW_ORIGINS`, `JWT_ACCESS_SECRET`)
- `ui/.env.example` (`VITE_ARTICLES_API_URL`)

---

## 🏃 Menjalankan Aplikasi

### 1. Menjalankan Server API (Port 5000)
```bash
cd applications/articles/server
npm ci
npm run seed          # isi MongoDB (idempotent); gunakan `node src/seed.js --dry-run` untuk validasi tanpa DB
npm test              # jalankan test kontrak, OpenAPI, seed, dan route API
npm run dev
```

Swagger UI tersedia di `http://localhost:5000/api/docs` (spesifikasi JSON di `/api/docs.json` dan salinan statis di [`documentations/api/openapi.articles.json`](../../documentations/api/openapi.articles.json)).

### 2. Menjalankan UI Pembaca Artikel (Port 5173)
```bash
cd applications/articles/ui
npm ci
npm run dev
```

Aplikasi web pembaca artikel akan aktif di `http://localhost:5173`.
