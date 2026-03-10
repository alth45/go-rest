# 📚 Book API

REST API untuk manajemen data buku, dibangun dengan **Go** menggunakan pure `net/http` stdlib — tanpa framework eksternal.

## 🏗️ Tech Stack

- **Language**: Go 1.22+
- **Database**: PostgreSQL
- **Auth**: JWT (golang-jwt)
- **Migration**: golang-migrate
- **Testing**: testify
- **Password Hashing**: bcrypt

---

## 📁 Struktur Project

```
book-api/
├── main.go
├── .env
├── .env.example
├── config/
│   └── config.go           # Load konfigurasi dari .env
├── db/
│   ├── db.go               # Koneksi PostgreSQL
│   └── migrate.go          # Auto migration saat server start
├── migrations/
│   ├── 000001_create_users_table.up.sql
│   ├── 000001_create_users_table.down.sql
│   ├── 000002_create_books_table.up.sql
│   └── 000002_create_books_table.down.sql
├── internal/
│   ├── domain/             # Interface & model (inti bisnis)
│   │   ├── book.go
│   │   └── user.go
│   ├── usecase/            # Business logic
│   │   ├── book.go
│   │   ├── auth.go
│   │   ├── book_test.go
│   │   ├── auth_test.go
│   │   └── mock/
│   │       └── book_repo_mock.go
│   ├── repository/         # Implementasi query DB
│   │   ├── book.go
│   │   └── user.go
│   └── handler/            # HTTP handler
│       ├── book.go
│       └── auth.go
├── middleware/
│   ├── logger.go           # Request logger
│   └── auth.go             # JWT validator
├── router/
│   └── router.go
└── pkg/
    ├── apperror/           # Custom error types
    └── utils/              # Helper functions
```

---

## ⚙️ Arsitektur

```
Request → Middleware → Router → Handler → UseCase → Repository → PostgreSQL
```

Menggunakan **Clean Architecture** dengan dependency injection manual:

```
Handler     → hanya tau UseCase interface
UseCase     → hanya tau Repository interface
Repository  → implementasi SQL query
```

---

## 🚀 Getting Started

### Prerequisites

- Go 1.22+
- PostgreSQL
- golang-migrate CLI

### Install golang-migrate

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### Setup

**1. Clone repo & install dependencies**
```bash
git clone https://github.com/username/book-api.git
cd book-api
go mod tidy
```

**2. Buat database PostgreSQL**
```sql
CREATE DATABASE bookapi;
```

**3. Setup environment**
```bash
cp .env.example .env
```

Edit `.env` sesuai konfigurasi lo:
```env
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=bookapi
DB_SSLMODE=disable

JWT_SECRET=your-strong-secret-key
JWT_EXPIRY_HOURS=24
```

**4. Jalankan server**
```bash
go run main.go
```

Migration akan otomatis dijalankan saat server start.

```
Migrations applied successfully!
Database connected!
Server running on http://localhost:8080
```

---

## 📡 API Endpoints

### Auth

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| POST | `/auth/register` | Register user baru | ❌ |
| POST | `/auth/login` | Login & dapat token | ❌ |

### Books

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| GET | `/books` | Get semua buku | ✅ |
| POST | `/books` | Tambah buku baru | ✅ |
| GET | `/books/{id}` | Get buku by ID | ✅ |
| PUT | `/books/{id}` | Update buku | ✅ |
| DELETE | `/books/{id}` | Hapus buku | ✅ |

---

## 🔐 Authentication

API menggunakan **JWT Bearer Token**. Setelah login, sertakan token di setiap request:

```
Authorization: Bearer <token>
```

---

## 📝 Contoh Request

### Register
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"secret123"}'
```

### Login
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"secret123"}'
```

### Get All Books
```bash
curl http://localhost:8080/books \
  -H "Authorization: Bearer <token>"
```

### Create Book
```bash
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"title":"The Go Programming Language","author":"Donovan","year":2015}'
```

### Update Book
```bash
curl -X PUT http://localhost:8080/books/<id> \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"title":"Updated Title","author":"Donovan","year":2016}'
```

### Delete Book
```bash
curl -X DELETE http://localhost:8080/books/<id> \
  -H "Authorization: Bearer <token>"
```

---

## 📦 Response Format

Semua response menggunakan format yang konsisten:

**Success**
```json
{
  "success": true,
  "data": { ... }
}
```

**Error**
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "validation failed",
    "details": [
      "title is required",
      "year must be between 1000 and 2100"
    ]
  }
}
```

### Error Codes

| Code | HTTP Status | Keterangan |
|------|-------------|------------|
| `VALIDATION_ERROR` | 400 | Input tidak valid |
| `UNAUTHORIZED` | 401 | Token tidak valid / missing |
| `NOT_FOUND` | 404 | Resource tidak ditemukan |
| `CONFLICT` | 409 | Data sudah ada (misal: email duplikat) |
| `INTERNAL_ERROR` | 500 | Server error |

---

## 🧪 Testing

```bash
# Run semua test
go test ./...

# Verbose
go test ./... -v

# Dengan coverage
go test ./... -cover

# Test spesifik
go test ./internal/usecase/... -v -run TestCreate
```

---

## 🗃️ Database Migration

```bash
# Apply semua migration
migrate -path ./migrations -database "postgres://user:pass@localhost:5432/bookapi?sslmode=disable" up

# Rollback 1 step
migrate -path ./migrations -database "postgres://user:pass@localhost:5432/bookapi?sslmode=disable" down 1

# Cek versi aktif
migrate -path ./migrations -database "postgres://user:pass@localhost:5432/bookapi?sslmode=disable" version

# Buat migration baru
migrate create -ext sql -dir migrations -seq nama_migration
```

---

## 📄 License

MIT