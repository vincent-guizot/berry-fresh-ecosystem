# Dokumentasi Berry Fresh Ecosystem

Dokumentasi ekosistem dikelompokkan berdasarkan topik agar mudah dinavigasi.

```text
documentations/
  README.md                 ← indeks ini
  api/                      ← spesifikasi OpenAPI 3.0.3 (Core API & Articles Server)
  architecture/             ← master blueprint & diagram alur sistem
  database/                 ← skema & ERD DBML (16 skema, 27 tabel)
  guides/                   ← panduan instalasi, backend, frontend, & non-IT
```

## Spesifikasi API (`documentations/api/`)

| Dokumen | Kegunaan |
| ------- | -------- |
| [OpenAPI 3.0.3 — Core API (`openapi.json`)](./api/openapi.json) | Kontrak request/response seluruh endpoint Core API (juga disajikan di `/api/docs` & `/api/docs.json`) |
| [OpenAPI 3.0.3 — Articles API (`openapi.articles.json`)](./api/openapi.articles.json) | Kontrak request/response seluruh endpoint Articles Server (`10` paths / `12` operasi / `8` schemas) |

## Arsitektur (`documentations/architecture/`)

| Dokumen | Kegunaan |
| ------- | -------- |
| [Master Blueprint](./architecture/BERRY_FRESH_MASTER_BLUEPRINT.md) | Rancangan menyeluruh ekosistem Farm → Harvest → Retail → E-Commerce |
| [Diagrams & Flows](./architecture/DIAGRAMS_AND_FLOWS.md) | Diagram alur Checkout FEFO & sinkronisasi offline POS |

## Basis Data (`documentations/database/`)

| Dokumen | Kegunaan |
| ------- | -------- |
| [Berry Fresh ERD (DBML)](./database/berryfresh_erd.dbml) | Skema DBML 16 domain, 27 tabel, dan 11 enum untuk `dbdiagram.io` |

## Panduan Instalasi (`documentations/guides/`)

| Dokumen | Kegunaan |
| ------- | -------- |
| [Indeks Panduan](./guides/README.md) | Ringkasan panduan instalasi lokal |
| [Panduan Non-IT](./guides/PANDUAN_INSTALASI_NON_IT.md) | Langkah instalasi ramah pemula |
| [Panduan Back-End](./guides/PANDUAN_BACKEND.md) | Go 1.24, PostgreSQL Port 1000 / Neon fallback, 9 migrasi & 18 seeder |
| [Panduan Front-End](./guides/PANDUAN_FRONTEND.md) | Menjalankan Shop (`3000`), Studio (`3001`), POS (`3002`), & Articles UI (`5173`) |

---

## Tautan Aplikasi

- [README Root Ekosistem](../README.md)
- [Core API & Worker (`applications/core`)](../applications/core/README.md)
- [Shop E-Commerce (`applications/shop`)](../applications/shop/README.md)
- [Studio Backoffice (`applications/studio`)](../applications/studio/README.md)
- [POS Cashier (`applications/pos`)](../applications/pos/README.md)
- [Articles Knowledge Hub (`applications/articles`)](../applications/articles/README.md)
