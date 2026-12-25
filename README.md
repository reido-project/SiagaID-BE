# SiagaID Backend

Backend API untuk SiagaID, layanan pencarian fasilitas darurat (pemadam kebakaran, polisi, dan fasilitas kesehatan) beserta kontaknya, serta assistant berbasis Google Gemini.

## Fitur

- Pencarian dan detail fasilitas berdasarkan data wilayah.
- Pencarian fasilitas terdekat menggunakan koordinat.
- Endpoint assistant untuk membantu pencarian informasi fasilitas.

## Teknologi

- Go dan Fiber v3 untuk REST API.
- PostgreSQL, MySQL, atau MariaDB sebagai database API (SQLite juga didukung oleh konfigurasi API).
- Prisma 7 dan TypeScript untuk schema, migrasi, dan seeder data.
- Google Gemini API untuk fitur assistant.

## Struktur Project

```text
.
├── api/                    # Backend Go/Fiber dan endpoint API
├── external/nodejs/        # Prisma schema, migrasi, dan seeder
├── .env.example            # Contoh konfigurasi environment
└── README.md
```

## Persyaratan

- Go versi yang memenuhi `go.mod` (Go 1.27.3 atau lebih baru).
- Node.js 18 atau lebih baru dan npm.
- Database PostgreSQL atau MySQL/MariaDB yang dapat diakses.
- API key Google Gemini untuk mengaktifkan assistant.

## Instalasi dan Konfigurasi

1. Clone repository dan masuk ke direktori project:

   ```bash
   git clone <URL_REPOSITORY>
   cd SiagaID-BE
   ```

2. Salin `.env.example` menjadi `.env` di root repository. Isi variabel yang diperlukan sesuai lingkungan lokal. Jangan commit `.env` atau membagikan kredensial/API key.

   ```bash
   cp .env.example .env
   ```

   Di Windows PowerShell, gunakan `Copy-Item .env.example .env`.

3. Siapkan database dan pastikan database utama serta pengguna database sudah tersedia. Pilih `DB_DRIVER` sesuai database. Prisma membutuhkan database bayangan (shadow database) terpisah untuk perintah migrasi pengembangan.

   Contoh konfigurasi PostgreSQL:

   ```dotenv
   APP_NAME=SiagaID
   APP_VERSION=1.0.0
   APP_PORT=8080
   APP_TIMEZONE=Asia/Jakarta

   DB_DRIVER=postgres
   DB_HOST=127.0.0.1
   DB_PORT=5432
   DB_USER=siagaid
   DB_PASSWORD=ganti_dengan_password_lokal
   DB_NAME=siagaid
   SHADOW_DATABASE=siagaid_shadow
   POSTGRES_SSLMODE=disable

   GEMINI_API_KEY=isi_dengan_api_key_gemini
   GEMINI_MODEL=gemini-3.1-flash-lite
   GEMINI_TIMEOUT_SECONDS=30
   GEMINI_RATE_LIMIT=10
   ```

   Untuk MySQL/MariaDB, gunakan `DB_DRIVER=mysql` atau `mariadb`, sesuaikan `DB_PORT` (umumnya `3306`), dan konfigurasi `MARIADB_CHARSET`/`MARIADB_TLS` bila diperlukan. Variabel pool database (`DB_MAX_OPEN_CONNS`, `DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME`, `DB_CONN_MAX_IDLE_TIME`) bersifat opsional.

   Catatan: file `.env.example` menyediakan nama variabel, tetapi sejumlah nilai contoh diawali `#` dan karena itu dianggap komentar dotenv. Isi nilai aktif di `.env` tanpa awalan `#`. `APP_NAME` dan `APP_VERSION` dipakai untuk nama aplikasi, walaupun belum tercantum di contoh.

## Menyiapkan Database dan Data

Perintah Prisma dijalankan dari direktori `external/nodejs`. Resolver Prisma membaca `.env` dari root repository.

```bash
cd external/nodejs
npm ci
npx prisma migrate deploy
npx prisma generate
```

Untuk membuat migrasi baru saat mengembangkan schema, gunakan `npx prisma migrate dev --name <nama_migrasi>` (pastikan shadow database sudah dibuat dan dapat diakses). Seeder tersedia di `prisma/seeder/seeder.ts`; untuk menjalankannya secara langsung:

```bash
npx tsx prisma/seeder/seeder.ts
```

Seeder memuat data kota, kecamatan, fasilitas, dan kontak yang disediakan project. Jalankan dari `external/nodejs` setelah database dan schema siap.

## Menjalankan API

Dari root repository, jalankan:

```bash
cd api
go mod download
go run .
```

Server memakai `PORT`, lalu `APP_PORT`, dan jika keduanya kosong memakai port `8080`. Karena `.env` dimuat relatif terhadap direktori proses sebagai `../.env`, jalankan perintah dari folder `api` agar konfigurasi root terbaca.

## Endpoint API

| Method | Endpoint             | Deskripsi                         |
| ------ | -------------------- | --------------------------------- |
| GET    | `/facilities/`       | Pencarian fasilitas               |
| GET    | `/facilities/nearby` | Pencarian fasilitas terdekat      |
| GET    | `/facilities/:id`    | Detail fasilitas berdasarkan ID   |
| POST   | `/assistant/chat`    | Interaksi dengan assistant Gemini |

Detail parameter request dan format response mengikuti implementasi handler di `api/modules/`.

## Mode Diagnostik

API menerima flag `-D` untuk mode diagnostik. Saat aktif, daftar route akan ditulis ke `routes.txt` pada direktori kerja proses.

```bash
go run . -D
```

## Lisensi dan Penggunaan Dependensi

Project menggunakan library pihak ketiga yang tercatat di `api/go.mod` dan `external/nodejs/package.json`. Periksa lisensi masing-masing dependensi sebelum distribusi. Jangan menyalin karya atau source code peserta lain. Pastikan source code yang dipublikasikan sesuai dengan aplikasi yang dipresentasikan dan dapat dipertanggungjawabkan oleh tim.
