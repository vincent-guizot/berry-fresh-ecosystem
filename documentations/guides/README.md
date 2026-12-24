# 📚 Panduan Instalasi & Menjalankan Ekosistem Berry Fresh

Direktori dokumentasi panduan instalasi resmi **Berry Fresh Ecosystem** dalam Bahasa Indonesia.

---

## 📂 Daftar Panduan Tersedia

| No | File Panduan | Deskripsi & Target Pengguna |
|:---:|---|---|
| 1 | [PANDUAN_INSTALASI_NON_IT.md](PANDUAN_INSTALASI_NON_IT.md) | **Panduan Lengkap untuk Non-IT / Pemula:** Instruksi langkah-demi-langkah dari mengunduh perangkat lunak (Node.js, Go, Git, PostgreSQL Port 1000) hingga menjalankan seluruh aplikasi. |
| 2 | [PANDUAN_BACKEND.md](PANDUAN_BACKEND.md) | **Panduan Back-End & Database:** Konfigurasi Go 1.24, PostgreSQL lokal Port 1000 (serta fallback dari Neon), 9 skrip migrasi, 18 file seeder JSON, dan outbox worker. |
| 3 | [PANDUAN_FRONTEND.md](PANDUAN_FRONTEND.md) | **Panduan Front-End:** Menjalankan 4 aplikasi antarmuka (Shop Next.js port 3000, Studio port 3001, POS port 3002, dan Articles UI port 5173). |

---

## ⚡ Skrip Otomatis Database 1-Klik

Skrip otomatis database tersedia di **root repositori** (membuat database, menjalankan 9 migrasi skema, dan mengisi 18 data awal JSON ke PostgreSQL port 1000):

- **Windows Command Prompt:** klik dua kali [`setup-db.bat`](../../setup-db.bat).
- **Windows PowerShell:** jalankan [`setup-db.ps1`](../../setup-db.ps1).
