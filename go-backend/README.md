# Smart Umrah — Backend Golang

Migrasi backend **Smart Umrah** dari Laravel (PHP) ke **Golang** dengan tampilan Bootstrap 5 yang sama, SQLite pure-Go (tanpa install database server), auto-migrate & auto-seed.

## Fitur
- Landing page & daftar paket umrah aktif
- Autentikasi (Register, Login, Logout, Remember Me, CSRF protection, Forgot Password + OTP + Reset Password)
- Portal Jamaah: Dashboard, Detail Paket, Pendaftaran + Draft + Upload KTP/Paspor, Pembayaran + Upload Bukti, Status Pembayaran, Cetak Invoice PDF
- Panel Admin: Dashboard + Search, Manajemen Jamaah (list, detail, edit, verifikasi, hapus), Belum Verifikasi, CRUD Paket Umrah, Manajemen Pendaftaran, Verifikasi Pembayaran, Export Excel (`.xlsx`), Cetak Invoice PDF

## Cara Menjalankan

```powershell
cd go-backend
go run ./cmd/server
```

Atau jalankan binary hasil build:

```powershell
cd go-backend
go build -o smart-umrah.exe ./cmd/server
.\smart-umrah.exe
```

Akses di browser: `http://localhost:8080`

## Environment Variable (Opsional)
- `PORT` (default: `8080`)
- `DB_PATH` (default: `storage/sutech.db`)
- `UPLOAD_DIR` (default: `storage/uploads`)

## Akun Demo (Auto-Seed)
- **Admin:** `admin@smartumrah.test` / `password`
- **Jamaah:** `siti.aminah@email.com` / `password`
