# Books API

Books API adalah RESTful API sederhana untuk manajemen data buku menggunakan Go dan PostgreSQL.

## Fitur
- CRUD Buku (Create, Read, Update, Delete)
- Struktur folder clean architecture
- Migrasi database dengan golang-migrate
- Dokumentasi Swagger/OpenAPI

## Instalasi & Menjalankan

1. **Clone repository ini.**
2. **Copy dan edit file `.env`** sesuai konfigurasi database PostgreSQL Anda.
3. **Jalankan migrasi database:**
   ```sh
   migrate -path ./migrations -database "postgres://<user>:<password>@localhost:5432/<dbname>?sslmode=disable" up
   ```
4. **Jalankan aplikasi:**
   ```sh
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

## Contoh JSON Buku

```json
{
  "id": 1,
  "title": "Judul Buku",
  "author": "Penulis",
  "description": "Deskripsi",
  "year": 2024
}
```

## Dokumentasi Swagger

Lihat dokumentasi lengkap di file [swagger.yaml](./docs/swagger.yaml).  
Swagger dapat divisualisasikan menggunakan [Swagger Editor Online](https://editor.swagger.io/).

---
