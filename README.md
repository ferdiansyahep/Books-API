# Books API

Books API adalah RESTful API sederhana untuk manajemen data buku menggunakan Go dan PostgreSQL.

## Fitur
- CRUD Buku (Create, Read, Update, Delete)
- Struktur folder clean architecture
- Migrasi database dengan golang-migrate

## Instalasi

1. Clone repository ini.
2. Copy `.env` dan sesuaikan konfigurasi database.
3. Jalankan migrasi database:
   ```
   migrate -path ./migrations -database "postgres://<user>:<password>@localhost:5432/<dbname>?sslmode=disable" up
   ```
4. Jalankan aplikasi:
   ```
   go run main.go
   ```

## Endpoint

| Method | Endpoint         | Deskripsi           |
|--------|------------------|---------------------|
| GET    | /books           | List semua buku     |
| GET    | /books/{id}      | Detail buku         |
| POST   | /books           | Tambah buku         |
| PUT    | /books/{id}      | Update buku         |
| DELETE | /books/{id}      | Hapus buku          |

## Format JSON Buku

```json
{
  "id": 1,
  "title": "Judul Buku",
  "author": "Penulis",
  "description": "Deskripsi",
  "year": 2024
}
```

## Swagger

Lihat dokumentasi Swagger di file [swagger.yaml](./swagger.yaml).
