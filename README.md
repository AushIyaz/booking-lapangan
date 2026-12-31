# Booking Lapangan API

REST API sederhana untuk studi kasus **Booking Lapangan** (3 lapangan: futsal, badminton, basket), dibangun dengan Go dan PostgreSQL. Tanpa framework, tanpa login/auth, tanpa frontend — hanya standard library `net/http` + driver `github.com/jackc/pgx/v5`.

Alur kode ringkas: `repository -> service -> handler` (di-wiring di `cmd/api/main.go`). Repository bicara SQL ke PostgreSQL, service memvalidasi input, handler menerjemahkan HTTP/JSON dan memetakan error ke status HTTP.

## Prasyarat

- **Go** versi terbaru yang sesuai baris `go` di `go.mod` (routing `http.ServeMux` memakai pola `"GET /bookings/{id}"` dan `r.PathValue("id")`, tersedia sejak Go 1.22).
- **PostgreSQL** yang sudah terpasang dan berjalan (tidak perlu Docker).
- **`psql`** tersedia di PATH (datang bersama PostgreSQL).
- **`curl.exe`** (sudah ada di Windows 10/11) untuk mencoba endpoint.

## Endpoint

| Method & Path        | Contoh respons sukses                     |
| -------------------- | ------------------------------------------ |
| `GET /courts`        | `200 OK`, list lapangan (`[]` jika kosong) |
| `POST /bookings`     | `201 Created`, booking yang baru dibuat    |
| `GET /bookings/{id}` | `200 OK`, detail booking                   |

Error memakai format `{"error": "..."}`: `400` input tidak valid, `404` lapangan/booking tidak ditemukan, `409` slot sudah dibooking, `500` error server.

## Menyiapkan database

Buat database kosong bernama `booking_lapangan`, lalu jalankan skema dan seed. Urutan: `schema.sql` dulu (membuat tabel `courts` dan `bookings`), baru `seed.sql` (3 lapangan awal):

```powershell
# buat database (pilih salah satu cara)
createdb -U postgres booking_lapangan
# atau:
psql -U postgres -c "CREATE DATABASE booking_lapangan;"

# jalankan skema lalu seed
psql "postgres://postgres:password@localhost:5432/booking_lapangan" -f sql/schema.sql
psql "postgres://postgres:password@localhost:5432/booking_lapangan" -f sql/seed.sql
```

Ganti `password` sesuai password user PostgreSQL kamu. Seed memakai `ON CONFLICT (name) DO NOTHING`, jadi aman dijalankan berulang.

## Menjalankan server (PowerShell)

```powershell
$env:DATABASE_URL = "postgres://postgres:password@localhost:5432/booking_lapangan?sslmode=disable"
$env:PORT = "8080"   # opsional, default 8080

go mod tidy
go run ./cmd/api
```

Server mencetak `server listening on :8080` bila berhasil. Jika `DATABASE_URL` kosong, program berhenti dengan pesan error yang jelas.

## Contoh request

**200 — lihat daftar lapangan:**

```powershell
curl.exe http://localhost:8080/courts
```

**201 — buat booking baru:**

```powershell
curl.exe -X POST http://localhost:8080/bookings -H "Content-Type: application/json" -d '{"court_id": 1, "customer_name": "Budi", "booking_date": "2026-12-30", "start_hour": 19}'
```

**200 — lihat satu booking** (ganti `1` dengan id hasil POST):

```powershell
curl.exe http://localhost:8080/bookings/1
```

**404 — booking tidak ditemukan:**

```powershell
curl.exe http://localhost:8080/bookings/9999
```

**409 — slot yang sama dibooking dua kali** (jalankan perintah POST yang sama persis dengan contoh 201 di atas):

```powershell
curl.exe -X POST http://localhost:8080/bookings -H "Content-Type: application/json" -d '{"court_id": 1, "customer_name": "Budi", "booking_date": "2026-12-30", "start_hour": 19}'
# -> 409 Conflict, {"error": "slot already booked"}
```

Contoh 404 lain: POST dengan `court_id` yang tidak ada (mis. `9999`) juga menghasilkan `404` (`court not found`).

## Mekanisme anti double-booking (concurrency)

Slot booking dijamin unik oleh constraint database:

```sql
UNIQUE (court_id, booking_date, start_hour)
```

Repository **tidak** melakukan `SELECT` cek jadwal lalu `INSERT`, karena pola itu punya *race condition*: dua request yang masuk bersamaan bisa sama-sama membaca "slot kosong" lalu sama-sama `INSERT`.

Sebaliknya, `CreateBooking` langsung `INSERT ... RETURNING ...`. Bila slot ternyata sudah terisi, PostgreSQL menolak `INSERT` kedua dengan error `23505` (`unique_violation`), yang di kode dipetakan (`errors.As` ke `*pgconn.PgError`) menjadi `ErrSlotAlreadyBooked` → HTTP `409 Conflict`. Jadi walau dua request masuk pada detik yang sama, hanya satu yang menang — sisanya ditolak database secara atomik. Hal yang sama berlaku untuk `court_id` tidak valid: `23503` (`foreign_key_violation`) dipetakan ke `ErrCourtNotFound` → `404` (`booking_date::text` dipakai di SQL agar tanggal selalu tampil sebagai `"YYYY-MM-DD"` di JSON).

## Struktur folder

```
cmd/api/main.go            entry point: env, pgxpool, wiring, routing, HTTP server
sql/schema.sql             tabel courts & bookings (+ UNIQUE anti double-booking)
sql/seed.sql               3 lapangan awal
internal/domain/           struct Court, Booking, CreateBookingRequest, sentinel error
internal/repository/       SQL murni via pgxpool + pemetaan SQLSTATE
internal/service/          validasi input & logika bisnis
internal/handler/          decode JSON, panggil service, tulis response JSON
```
