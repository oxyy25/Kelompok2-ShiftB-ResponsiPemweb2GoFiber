# Lab Booking — Sistem Peminjaman Laboratorium
> Aplikasi web untuk mengajukan peminjaman ruang laboratorium oleh mahasiswa, dengan persetujuan oleh laboran (admin).
---
## 📌 Informasi Kelompok
- **Nomor Kelompok:** [Nomor Kelompok]
- **Shift Praktikum:** [Shift Praktikum]
---
## 👥 Anggota Kelompok
| No | Nama Lengkap | NIM | Shift Awal | Shift Akhir | Jobdesk / Kontribusi | Link Video Penjelasan |
|---|---|---|---|---|---|---|
| 1 | M. Fawaz Akbar | H1H024046 | B | B | Auth, fondasi proyek, dan deployment | [YouTube/Drive](https://...) |
| 2 | Gerard Roland Kusuma Sarwoko | H1H024047 | [Shift Awal] | [Shift Akhir] | CRUD Peminjaman | [YouTube/Drive](https://...) |
| 3 | Finda Wulan Febrianti | H1H024055 | [Shift Awal] | [Shift Akhir] | CRUD Lab | [YouTube/Drive](https://...) |
| 4 | Muhammad Raihan Izzuddin Ismadi | H1H024056 | [Shift Awal] | [Shift Akhir] | CRUD Alat | [YouTube/Drive](https://...) |
---
## 📖 Deskripsi Aplikasi
Sistem peminjaman laboratorium berbasis web yang memungkinkan mahasiswa melihat daftar lab dan alat, lalu mengajukan peminjaman lab pada tanggal dan jam tertentu. Admin (laboran) dapat menyetujui atau menolak pengajuan. Sistem secara otomatis menolak pengajuan yang jamnya bentrok dengan peminjaman yang sudah disetujui di lab yang sama.

**Target pengguna:**
- **Mahasiswa** — melihat lab dan alat, mengajukan, mengubah, dan membatalkan peminjaman miliknya sendiri.
- **Admin (laboran)** — mengelola semua data lab, alat, dan peminjaman; menyetujui atau menolak pengajuan.

Registrasi publik selalu menghasilkan role `mahasiswa`. Akun admin dibuat lewat seed data.

**Status peminjaman:** `menunggu` → `disetujui` / `ditolak` → `selesai`. Pembatalan oleh pemilik dilakukan lewat `DELETE` saat status masih `menunggu`.
---
## ⚙️ Penjelasan Teknis
### 1. Teknologi (Tech Stack)
- **Backend:** Go 1.27 + Fiber v3
- **ORM:** GORM
- **Frontend:** HTML / CSS / JavaScript (multi-halaman, tanpa framework)
- **Database:** MySQL / MariaDB
- **Library / Package:**
  - `go-playground/validator` v10 — validasi input
  - `golang-jwt/jwt` v5 — JSON Web Token
  - `golang.org/x/crypto` (bcrypt) — hash password
  - `joho/godotenv` — baca file `.env`

### 2. Fitur Utama & Modul

#### Autentikasi & Otorisasi 
- Registrasi (role otomatis `mahasiswa`), login (JWT), profil, logout (token dihapus di frontend)
- Password di-hash dengan bcrypt dan tidak pernah muncul di respons (`json:"-"`)
- Middleware `RequireAuth` (cek & parse JWT) dan `HanyaPeran("admin")` (cek role, 403 jika tidak sesuai)
- Guard halaman di frontend: redirect ke login jika token tidak ada atau kedaluwarsa

#### CRUD Lab 
- Daftar lab dengan pencarian (`search` nama/lokasi) dan pagination
- Detail lab dengan `Preload("Alat")`
- Tambah, ubah, hapus lab (khusus admin)
- Hapus ditolak (409) jika lab masih punya alat atau peminjaman aktif
- Validasi: `nama` wajib (3-100 karakter), `lokasi` wajib, `kapasitas` wajib dan > 0
- Seed data: admin awal, beberapa lab & alat

#### CRUD Alat 
- Daftar alat dengan pencarian (nama/kode), filter `lab_id` dan `kondisi`, `Preload("Lab")`, dan pagination
- Tambah, ubah, hapus alat (khusus admin)
- Validasi: `lab_id` wajib dan harus ada, `kode` unik (duplikat → 409), `jumlah` >= 0, `kondisi` ∈ `baik | rusak_ringan | rusak_berat`

#### CRUD Peminjaman 
- Daftar peminjaman: mahasiswa hanya melihat miliknya, admin melihat semua. Filter `status`, `lab_id`, `tanggal`. `Preload("Lab")`, `Preload("User")`
- Ajukan peminjaman: `user_id` dari token, status awal `menunggu`
- Ubah peminjaman: hanya pemilik dan hanya jika status `menunggu`
- `PATCH /:id/status` khusus admin: setujui, tolak, atau selesaikan (dengan catatan)
- Hapus (pembatalan): pemilik hanya jika `menunggu`, admin bebas
- Validasi tanggal tidak boleh di masa lalu, `jam_selesai` harus setelah `jam_mulai`
- Pengecekan bentrok jadwal (409), diulang saat admin menyetujui

### 3. Skema Data Singkat

```mermaid
erDiagram
    USERS ||--o{ PEMINJAMAN : mengajukan
    LAB   ||--o{ PEMINJAMAN : dipinjam
    LAB   ||--o{ ALAT       : memiliki

    USERS {
        uint id PK
        string nama
        string email UK
        string password "bcrypt"
        string role "admin | mahasiswa"
        datetime created_at
        datetime updated_at
    }
    LAB {
        uint id PK
        string nama UK
        string lokasi
        int kapasitas
        text deskripsi
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }
    ALAT {
        uint id PK
        uint lab_id FK
        string nama
        string kode UK
        int jumlah
        string kondisi "baik | rusak_ringan | rusak_berat"
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }
    PEMINJAMAN {
        uint id PK
        uint user_id FK
        uint lab_id FK
        date tanggal
        string jam_mulai "HH:MM"
        string jam_selesai "HH:MM"
        string keperluan
        string status "menunggu | disetujui | ditolak | selesai"
        string catatan "diisi admin"
        datetime created_at
        datetime updated_at
        datetime deleted_at
    }
```

### 4. Hak Akses per Role

| Aksi | Mahasiswa | Admin |
|---|---|---|
| Lihat lab dan alat | ✅ | ✅ |
| Tambah/ubah/hapus lab dan alat | ❌ 403 | ✅ |
| Ajukan peminjaman | ✅ | ✅ |
| Lihat peminjaman orang lain | ❌ 403 | ✅ |
| Ubah status (setujui/tolak) | ❌ 403 | ✅ |
| Tanpa token | ❌ 401 | ❌ 401 |

### 5. Daftar Endpoint

**Publik (tanpa token):**

| Method | Path | Keterangan |
|---|---|---|
| GET | `/api/status` | Cek API hidup |
| POST | `/api/auth/register` | Body: `nama, email, password` |
| POST | `/api/auth/login` | Body: `email, password` → `token, expires_at, user` |

**Auth (semua user login):**

| Method | Path | Keterangan |
|---|---|---|
| GET | `/api/auth/profil` | Data user dari token |
| PUT | `/api/auth/profil` | Ubah nama dan/atau password |
| GET | `/api/lab` | Daftar lab (search, pagination) |
| GET | `/api/lab/:id` | Detail lab + alat |
| GET | `/api/alat` | Daftar alat (search, filter, pagination) |
| GET | `/api/alat/:id` | Detail alat |
| GET | `/api/peminjaman` | Daftar peminjaman (filter, pagination) |
| GET | `/api/peminjaman/:id` | Detail peminjaman |
| POST | `/api/peminjaman` | Ajukan peminjaman |
| PUT | `/api/peminjaman/:id` | Ubah peminjaman (pemilik, status menunggu) |
| DELETE | `/api/peminjaman/:id` | Batalkan peminjaman |

**Admin only:**

| Method | Path | Keterangan |
|---|---|---|
| POST | `/api/lab` | Tambah lab |
| PUT | `/api/lab/:id` | Ubah lab |
| DELETE | `/api/lab/:id` | Hapus lab |
| POST | `/api/alat` | Tambah alat |
| PUT | `/api/alat/:id` | Ubah alat |
| DELETE | `/api/alat/:id` | Hapus alat |
| PATCH | `/api/peminjaman/:id/status` | Setujui / tolak / selesaikan |

---
## 🗂️ Struktur Folder

```
Responsi2-Pemweb2/
├── README.md
├── .gitignore
│
├── Backend/
│   ├── go.mod / go.sum
│   ├── .env.example
│   ├── cmd/api/
│   │   └── main.go
│   └── internal/
│       ├── config/
│       │   ├── config.go
│       │   └── database.go
│       ├── model/
│       │   ├── user.go
│       │   ├── lab.go
│       │   ├── alat.go
│       │   └── peminjaman.go
│       ├── dto/
│       │   ├── auth.go
│       │   ├── lab.go
│       │   ├── alat.go
│       │   └── peminjaman.go
│       ├── handler/
│       │   ├── status.go
│       │   ├── auth.go
│       │   ├── lab.go
│       │   ├── alat.go
│       │   └── peminjaman.go
│       ├── repository/
│       │   ├── user.go
│       │   ├── lab.go
│       │   ├── alat.go
│       │   └── peminjaman.go
│       ├── service/
│       │   ├── auth.go
│       │   └── peminjaman.go
│       ├── middleware/
│       │   ├── auth.go
│       │   ├── role.go
│       │   └── setup.go
│       ├── router/
│       │   ├── router.go
│       │   ├── lab.go
│       │   ├── alat.go
│       │   └── peminjaman.go
│       ├── response/
│       │   ├── response.go
│       │   └── error_handler.go
│       ├── validation/
│       │   └── validator.go
│       ├── util/
│       │   ├── jwt.go
│       │   ├── password.go
│       │   └── pagination.go
│       └── seed/
│           └── seed.go
│
└── Frontend/
    ├── index.html
    ├── login.html
    ├── register.html
    ├── dashboard.html
    ├── lab.html
    ├── alat.html
    ├── peminjaman.html
    ├── css/
    │   ├── style.css
    │   └── pages.css
    └── js/
        ├── config.js
        ├── api.js
        ├── auth.js
        ├── ui.js
        ├── navbar.js
        ├── lab.js
        ├── alat.js
        └── peminjaman.js
```

---
## 🚀 Panduan Instalasi Lokal

### Prasyarat
- Go >= 1.27
- MySQL / MariaDB
- Git

### Backend
```bash
# Clone repository
git clone <URL_REPOSITORY>
cd Responsi2-Pemweb2/Backend

# Konfigurasi environment
cp .env.example .env
# Edit .env: isi DB_USER, DB_PASSWORD, DB_NAME, JWT_SECRET

# Buat database
mysql -u root -p -e "CREATE DATABASE responsi2_pemweb2 CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# Jalankan backend (migrasi otomatis saat pertama kali)
go run ./cmd/api
```

### Frontend
```bash
# Buka folder frontend dengan VS Code, lalu jalankan Live Server (port 5500)
# Atau serve dengan cara lain di http://localhost:5500

# Pastikan CORS_ORIGIN di .env backend sesuai:
# CORS_ORIGIN=http://localhost:5500,http://127.0.0.1:5500
```

### Akun Default (dari seed)
| Role | Email | Password |
|---|---|---|
| Admin | *(sesuai `SEED_ADMIN_EMAIL` di `.env`)* | *(sesuai `SEED_ADMIN_PASSWORD` di `.env`)* |
| Mahasiswa | *(registrasi manual)* | — |

---
## 🔗 Link Deployment
- **Frontend:** [https://...](https://...)
- **Backend API:** [https://.../api/status](https://...)


### Frontend
```bash
# Buka folder frontend dengan VS Code, lalu jalankan Live Server (port 5500)
# Atau serve dengan cara lain di http://localhost:5500

# Pastikan CORS_ORIGIN di .env backend sesuai:
# CORS_ORIGIN=http://localhost:5500,http://127.0.0.1:5500
```

### Akun Default (dari seed)
| Role | Email | Password |
|---|---|---|
| Admin | *(sesuai `SEED_ADMIN_EMAIL` di `.env`)* | *(sesuai `SEED_ADMIN_PASSWORD` di `.env`)* |
| Mahasiswa | *(registrasi manual)* | — |

---
## 🔗 Link Deployment
- https://bb2.athafa.cloud/