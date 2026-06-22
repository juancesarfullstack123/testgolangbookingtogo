# Customer Management – Go REST API

Web service CRUD data **Customer** beserta **Keluarga** menggunakan Go dengan clean architecture, gorilla/mux router, PostgreSQL, dan frontend jQuery + Tailwind CSS.

---

## Tech Stack

| Komponen | Teknologi | Versi |
|---|---|---|
| Language | Go | 1.25.2 |
| Router | gorilla/mux | v1.8.1 |
| Database Driver | lib/pq (PostgreSQL) | v1.10.9 |
| Env Loader | joho/godotenv | v1.5.1 |
| Database | PostgreSQL | 18 |
| Frontend | jQuery | 3.7.1 |
| CSS Framework | Tailwind CSS | CDN v3 |

---

## Arsitektur

Project ini menggunakan **Clean Architecture** dengan pemisahan layer sebagai berikut:

```
Delivery (HTTP Handler)
    ↓
Use Case (Business Logic)
    ↓
Repository Interface (Domain Contract)
    ↓
Repository Implementation (PostgreSQL)
```

Setiap layer hanya bergantung ke layer di bawahnya melalui **interface**, bukan implementasi konkret — sehingga mudah di-swap (misal ganti DB) tanpa ubah business logic.

---

## Struktur Project

```
testgolang/
│
├── cmd/
│   └── main.go                         # Entry point + dependency injection
│
├── internal/
│   ├── domain/
│   │   ├── entity/                     # Struct model (pure Go, tanpa framework)
│   │   │   ├── customer.go
│   │   │   ├── family.go
│   │   │   └── nationality.go
│   │   └── repository/                 # Interface kontrak repository
│   │       ├── customer_repository.go
│   │       ├── family_repository.go
│   │       └── nationality_repository.go
│   │
│   ├── usecase/                        # Business logic
│   │   ├── customer_usecase.go
│   │   └── nationality_usecase.go
│   │
│   ├── repository/
│   │   └── mysql/                      # Implementasi PostgreSQL
│   │       ├── customer_repository.go
│   │       ├── family_repository.go
│   │       └── nationality_repository.go
│   │
│   └── delivery/
│       └── http/
│           ├── router.go               # gorilla/mux router + CORS middleware
│           └── handler/
│               ├── customer_handler.go
│               ├── nationality_handler.go
│               └── response.go
│
├── pkg/
│   └── database/
│       └── mysql.go                    # Koneksi PostgreSQL
│
├── web/
│   └── index.html                      # SPA frontend (jQuery + Tailwind)
│
├── migrations/
│   └── schema.sql                      # DDL PostgreSQL + seed data
│
├── .env                                # Konfigurasi environment (tidak di-commit)
├── .env.example                        # Template .env
├── go.mod
└── go.sum
```

---

## Database Schema

```
┌─────────────────────┐         ┌──────────────────────┐
│      customer        │         │     family_list       │
├─────────────────────┤         ├──────────────────────┤
│ cst_id (PK)         │────┐    │ fl_id (PK)           │
│ nationality_id (FK) │    └───>│ cst_id (FK)          │
│ cst_name            │         │ fl_relation           │
│ cst_dob             │         │ fl_name               │
│ cst_phoneNum        │         │ fl_dob                │
│ cst_email           │         └──────────────────────┘
└─────────────────────┘
         ↑
         │ FK
┌─────────────────────┐
│     nationality      │
├─────────────────────┤
│ nationality_id (PK) │
│ nationality_name     │
│ nationality_code     │
└─────────────────────┘
```

- Hapus `customer` → otomatis cascade hapus `family_list` (ON DELETE CASCADE)
- `customer.nationality_id` → FK ke tabel `nationality`

---

## Prasyarat

- Go **1.22+**
- PostgreSQL **14+**
- Browser modern (Chrome, Firefox, Edge)

---

## Instalasi & Setup

### 1. Clone / buka project

```bash
cd c:\laragon\www\testgolang
```

### 2. Install dependencies

```bash
go mod tidy
```

### 3. Setup database PostgreSQL

Buat database terlebih dahulu:

```sql
CREATE DATABASE testcompetition;
```

Jalankan migration schema:

```bash
psql -U postgres -d testcompetition -f migrations/schema.sql
```

Atau bisa langsung paste isi `migrations/schema.sql` di pgAdmin / DBeaver.

### 4. Konfigurasi environment

Copy `.env.example` ke `.env` lalu sesuaikan:

```bash
cp .env.example .env
```

Isi file `.env`:

```env
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASS=your_password
DB_NAME=testcompetition

APP_PORT=8080
```

### 5. Jalankan server

```bash
go run ./cmd/main.go
```

Output:

```
Server running at http://localhost:8080
```

### 6. Buka browser

```
http://localhost:8080
```

---

## API Endpoints

Base URL: `http://localhost:8080/api`

### Customer

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| `GET` | `/customers` | Ambil semua customer beserta keluarga |
| `GET` | `/customers/{id}` | Ambil detail 1 customer by ID |
| `POST` | `/customers` | Tambah customer baru |
| `PUT` | `/customers/{id}` | Update data customer |
| `DELETE` | `/customers/{id}` | Hapus customer (cascade ke keluarga) |

### Nationality

| Method | Endpoint | Deskripsi |
|--------|----------|-----------|
| `GET` | `/nationalities` | Ambil semua data kewarganegaraan |

---

## Contoh Request & Response

### POST `/api/customers`

**Request Body:**

```json
{
  "nationality_id": 1,
  "cst_name": "Budi Santoso",
  "cst_dob": "1990-05-15",
  "cst_phoneNum": "08123456789",
  "cst_email": "budi@email.com",
  "family": [
    {
      "fl_name": "Siti Rahayu",
      "fl_relation": "Istri",
      "fl_dob": "1993-08-20"
    },
    {
      "fl_name": "Andi Santoso",
      "fl_relation": "Anak",
      "fl_dob": "2015-03-10"
    }
  ]
}
```

**Response `201 Created`:**

```json
{
  "cst_id": 1,
  "nationality_id": 1,
  "cst_name": "Budi Santoso",
  "cst_dob": "1990-05-15",
  "cst_phoneNum": "08123456789",
  "cst_email": "budi@email.com",
  "family": [
    {
      "fl_id": 1,
      "cst_id": 1,
      "fl_relation": "Istri",
      "fl_name": "Siti Rahayu",
      "fl_dob": "1993-08-20"
    }
  ]
}
```

### GET `/api/customers`

**Response `200 OK`:**

```json
[
  {
    "cst_id": 1,
    "nationality_id": 1,
    "cst_name": "Budi Santoso",
    "cst_dob": "1990-05-15",
    "cst_phoneNum": "08123456789",
    "cst_email": "budi@email.com",
    "nationality": {
      "nationality_id": 1,
      "nationality_name": "Indonesia",
      "nationality_code": "ID"
    },
    "family": [...]
  }
]
```

### DELETE `/api/customers/{id}`

**Response `200 OK`:**

```json
{
  "message": "deleted successfully"
}
```

---

## Frontend

Single Page Application di `web/index.html` — tidak perlu build tool, langsung jalan dari browser.

Fitur:
- Tabel data customer dengan badge kewarganegaraan dan jumlah anggota keluarga
- Modal tambah / edit customer dengan form dinamis keluarga
- Konfirmasi hapus dengan dialog
- Toast notification sukses / error
- Responsive layout (Tailwind CSS)

Semua komunikasi ke backend menggunakan **jQuery AJAX** (`$.getJSON`, `$.ajax`).

---

## Environment Variables

| Variable | Default | Keterangan |
|----------|---------|------------|
| `DB_HOST` | `127.0.0.1` | Host PostgreSQL |
| `DB_PORT` | `5432` | Port PostgreSQL |
| `DB_USER` | `postgres` | Username database |
| `DB_PASS` | _(kosong)_ | Password database |
| `DB_NAME` | `testgolang` | Nama database |
| `APP_PORT` | `8080` | Port HTTP server |

---

## Build untuk Production

```bash
go build -o customer-app.exe ./cmd/main.go
```

Jalankan binary:

```bash
./customer-app.exe
```

> Pastikan file `.env` ada di direktori yang sama dengan binary, atau set environment variable langsung di sistem.

---

## .gitignore yang Disarankan

```gitignore
.env
*.exe
*.out
vendor/
```
