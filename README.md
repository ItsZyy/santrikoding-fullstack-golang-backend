# Backend API - Golang

Backend REST API yang dikembangkan menggunakan Golang sebagai bagian dari pembelajaran Fullstack Developer (Golang & React) di SantriKoding. Project ini berfokus pada pengembangan backend, pengelolaan database, autentikasi pengguna, serta implementasi RESTful API untuk operasi data pengguna.

Project ini dibuat sebagai latihan membangun backend terstruktur menggunakan framework Gin, ORM GORM, database MariaDB, dan berbagai library pendukung.

## 📚 Materi Pembelajaran

Project ini mencakup 8 materi utama yang telah dipelajari dan diimplementasikan.

### 01. Instalasi & Persiapan Backend (Golang)
- Persiapan environment pengembangan Golang.
- Inisialisasi project dan Go module.
- Pembuatan struktur dasar aplikasi backend.
- Konfigurasi server menggunakan Gin.

### 02. Database
- Konfigurasi koneksi database MariaDB.
- Integrasi database dengan backend menggunakan GORM.
- Pembuatan model database.
- Implementasi Auto Migration untuk pengelolaan struktur tabel.

### 03. JWT (JSON Web Token)
- Pengenalan mekanisme autentikasi berbasis token.
- Pembuatan dan penandatanganan JWT.
- Penggunaan token untuk autentikasi pengguna.
- Pengaturan secret key dan masa berlaku token.

### 04. Helpers
- Pembuatan helper untuk mendukung proses backend.
- Implementasi helper JWT untuk pembuatan token autentikasi.
- Penggunaan library Validator untuk validasi data.
- Penggunaan helper agar kode lebih terstruktur dan reusable.

### 05. Structs
- Pembuatan struktur data untuk kebutuhan API.
- Implementasi SuccessResponse dan ErrorResponse.
- Penggunaan struct untuk mengatur format response JSON.
- Penyesuaian struktur response agar konsisten.

### 06. RESTful API Auth
- Implementasi controller Register.
- Implementasi controller Login.
- Pembuatan route untuk autentikasi pengguna.
- Pengujian endpoint registrasi dan login.
- Penggunaan response JSON untuk mengembalikan hasil autentikasi.

### 07. RESTful API Users
Implementasi API untuk pengelolaan data pengguna dengan operasi CRUD.

- **FindUsers** — Mengambil daftar pengguna dari database.
- **CreateUser** — Menambahkan data pengguna baru.
- **FindUserById** — Mengambil detail pengguna berdasarkan ID.
- **UpdateUser** — Memperbarui data pengguna.
- **DeleteUser** — Menghapus data pengguna.
- Pembuatan route untuk setiap operasi.
- Pengujian endpoint menggunakan Postman.
- Implementasi middleware CORS untuk mendukung komunikasi lintas origin.

### 08. README.md & Screenshots Backend
- Penyusunan dokumentasi project.
- Pengorganisasian bukti dokumentasi proses pembelajaran.
- Penjelasan struktur project, fitur, dan teknologi yang digunakan.

## 🛠️ Teknologi & Library

| Teknologi | Kegunaan |
|---|---|
| Golang | Bahasa pemrograman backend |
| Gin | Framework HTTP dan REST API |
| GORM | ORM untuk pengelolaan database |
| MariaDB | Database relasional |
| JWT | Autentikasi berbasis token |
| bcrypt | Hashing password |
| godotenv | Pengelolaan konfigurasi environment |
| Validator | Validasi input dan data |
| CORS | Mengatur akses komunikasi lintas origin |
| Postman | Pengujian endpoint REST API |

## 📁 Struktur Project

```text
Backend - Golang/
├── config/          # Konfigurasi aplikasi dan environment
├── controllers/     # Handler untuk request API
├── database/        # Koneksi dan konfigurasi database
├── helpers/         # Fungsi pendukung dan reusable
├── middlewares/     # Middleware autentikasi dan request
├── models/          # Model dan struktur tabel database
├── routes/          # Konfigurasi endpoint API
├── structs/         # Struktur data dan response API
├── screenshot/      # Dokumentasi proses pembelajaran
├── main.go          # Entry point aplikasi
├── go.mod           # Definisi module dan dependencies
├── go.sum           # Checksum dependencies
└── README.md        # Dokumentasi project
```

## ⚙️ Persiapan Environment

Pastikan perangkat telah memiliki:

- Golang
- MariaDB Server
- Git
- Postman atau aplikasi sejenis untuk pengujian API

## 🚀 Instalasi & Menjalankan Project

Clone repository:

```bash
git clone <repository-url>
```

Masuk ke direktori project:

```bash
cd "Backend - Golang"
```

Download dependencies:

```bash
go mod tidy
```

Konfigurasikan environment dan database sesuai pengaturan aplikasi.

Jalankan backend:

```bash
go run main.go
```

Server berjalan menggunakan port yang ditentukan pada konfigurasi environment aplikasi.

## 🔐 Konfigurasi Environment

Project menggunakan environment variables untuk mengatur konfigurasi database, port aplikasi, dan JWT.

Contoh file `.env`:

```env
APP_PORT=3000

DB_HOST=localhost
DB_PORT=3306
DB_USER=your_database_user
DB_PASS=your_database_password
DB_NAME=db_golang

JWT_SECRET=your_jwt_secret
```

Sesuaikan konfigurasi dengan database lokal dan implementasi pada file config project.

**Catatan:** Jangan mengunggah file `.env` yang berisi kredensial asli ke repository publik.

## 🌐 RESTful API

API yang dikembangkan mencakup:

### Authentication
- Registrasi pengguna.
- Login pengguna.
- Pembuatan JWT untuk autentikasi.

### User Management
- Menampilkan daftar pengguna.
- Membuat pengguna baru.
- Menampilkan detail pengguna berdasarkan ID.
- Memperbarui data pengguna.
- Menghapus data pengguna.

API menggunakan format response JSON yang terstruktur melalui SuccessResponse dan ErrorResponse.

## 📸 Dokumentasi Pembelajaran

Seluruh bukti proses pembelajaran dan implementasi disimpan dalam folder `screenshot/`, yang dikelompokkan berdasarkan materi.

| Folder | Materi |
|---|---|
| `01 - Installasi & Persiapan Backend (Golang)` | Instalasi dan persiapan environment |
| `02 - Database` | Konfigurasi database dan integrasi GORM |
| `03 - JWT (JSON Web Token)` | Implementasi autentikasi JWT |
| `04 - Helpers` | Helper JWT dan Validator |
| `05 - Structs` | Struktur data dan response API |
| `06 - RESTful API Auth` | Implementasi dan pengujian Register & Login |
| `07 - RESTful API Users` | Implementasi dan pengujian API User CRUD |
| `08 - README.md & Screenshots Backend` | Dokumentasi project dan screenshot |

Dokumentasi tersebut mencakup proses implementasi, konfigurasi, pembuatan controller dan route, serta pengujian endpoint API menggunakan Postman.

## 🎯 Tujuan Pembelajaran

Project ini bertujuan untuk memahami dan menerapkan:

- Dasar pengembangan backend menggunakan Golang.
- Pembuatan REST API menggunakan Gin.
- Integrasi database MariaDB menggunakan GORM.
- Implementasi autentikasi dan token JWT.
- Validasi input dan hashing password.
- Pengembangan API dengan operasi CRUD.
- Penggunaan middleware dan konfigurasi CORS.
- Pengorganisasian kode backend ke dalam struktur project yang modular.
- Pengujian endpoint API dan dokumentasi proses pengembangan.

## 📖 Sumber Pembelajaran

SantriKoding — Fullstack Developer dengan Golang, React, dan TypeScript.

---

**Project:** Backend API - Golang  
**Learning Platform:** SantriKoding  
**Focus:** Backend Development | RESTful API | Database Management | Authentication
