Siap 💪 berikut README yang sudah disesuaikan dengan struktur dan konteks project kamu (`backend_go`, `frontend_next`, `db`, `docker-compose.yml`) — format dan gaya sama seperti contoh yang kamu kasih:

---

# 📌 Newsfeed App

Aplikasi **Newsfeed** sederhana untuk simulasi sosial media mini:

* **Backend:** Go (Fiber + GORM)
* **Frontend:** Next.js + TailwindCSS
* **Database:** PostgreSQL
* **Auth:** JWT (Access + Refresh Token)
* **Containerized:** Docker Compose

---

## 🗂️ Struktur Repo

```
.
├─ backend_go/
│  ├─ cmd/main.go
│  ├─ config/
│  ├─ database/
│  ├─ handlers/
│  ├─ middlewares/
│  ├─ models/
│  ├─ routes/
│  ├─ .env.example
│  ├─ Dockerfile
│  └─ go.mod / go.sum / vendor/
│
├─ frontend_next/
│  ├─ src/app/
│  ├─ public/
│  ├─ .env.example
│  └─ Dockerfile
│
├─ db/
│  └─ 01-schema.sql
│  └─ 02-seed.sql
│
└─ docker-compose.yml
```

---

## ⚙️ Environment

### `backend_go/.env.example`

```ini
DB_HOST=postgres
DB_PORT=5432
DB_USER=admin
DB_PASSWORD=admin
DB_NAME=newsfeed_db

JWT_SECRET=kode_rahasia_kita_yaitu_hrd_ganapatih_GantengCantik
```

### `frontend_next/.env.example`

```ini
NEXT_PUBLIC_API_URL=http://localhost:8080/api
```

---

## 🚀 Setup Instructions

### 1️⃣ Clone & Setup Dependency Go

```bash
git clone <url-repo>
cd Test_Ganapatih_Fullstack_Developer

cd backend_go
go mod tidy
go mod vendor
cd ..
```

### 2️⃣ Jalankan dengan Docker Compose

Pastikan **Docker sudah aktif**, lalu jalankan:

```bash
docker compose up --build
```

Akan otomatis menjalankan:

| Service  | URL                                                    | Keterangan                                   |
| -------- | ------------------------------------------------------ | -------------------------------------------- |
| Frontend | [http://localhost:3000](http://localhost:3000)         | Next.js UI                                   |
| Backend  | [http://localhost:8080/api](http://localhost:8080/api) | REST API                                     |
| Database | `localhost:5432`                                       | user=`admin`, pass=`admin`, db=`newsfeed_db` |

> Compose otomatis menjalankan `db/init.sql` untuk membuat struktur tabel dan seeding awal.

---

## 🧱 Database Schema

File `db/init.sql` berisi:

* **users** — data pengguna
* **posts** — konten postingan
* **follows** — relasi follower/followee
* **user_sessions** — refresh token

Dengan index & constraint:

* `idx_posts_user_id`
* `idx_follows_followee_id`
* `check_follower_not_followee`

Seeder akan otomatis menambahkan beberapa user & post awal.

---

## 🧩 API Documentation (Ringkas)

**Base URL:** `http://localhost:8080/api`

Gunakan header:

```
Authorization: Bearer <access_token>
```

### 🔑 Auth

#### `POST /register`

Body (form):

```json
{
  "username": "tester",
  "password": "12345"
}
```

Response:

```json
{ "id": 1, "username": "tester" }
```

#### `POST /login`

Body:

```json
{
  "username": "tester",
  "password": "12345"
}
```

Response:

```json
{
  "access_token": "<jwt_access>",
  "refresh_token": "<jwt_refresh>"
}
```

#### `POST /refresh`

Body:

```json
{ "refresh_token": "<jwt_refresh>" }
```

---

### 📰 Posts & Feed

#### `POST /posts` *(auth)*

Body:

```json
{ "content": "Halo dunia!" }
```

Response:

```json
{
  "id": 1,
  "user_id": 1,
  "username": "tester",
  "content": "Halo dunia!",
  "created_at": "2025-10-27T07:11:00Z"
}
```

#### `GET /feed` *(auth)*

Menampilkan feed dari user sendiri + user yang di-follow.

Response:

```json
{
  "page": 1,
  "posts": [
    {
      "id": 2,
      "username": "budi",
      "content": "Postingan budi",
      "created_at": "2025-10-27T07:30:00Z"
    }
  ]
}
```

---

### 👥 Follow System

#### `GET /suggestions`

Menampilkan user yang belum di-follow.

#### `POST /follow/:user_id`

Ikuti user tertentu.

#### `DELETE /follow/:user_id`

Berhenti mengikuti user.

---

## 🧭 Manual Test (via Postman / HTTPie)

1. **Register**

   <img width="1919" height="1019" alt="image" src="https://github.com/user-attachments/assets/90bd5d53-9464-4ad4-a4f4-ea5e8350da2e" />
   <img width="1919" height="984" alt="image" src="https://github.com/user-attachments/assets/a306bbc2-6da9-4522-901a-64205eee83e4" />
   <img width="1919" height="1021" alt="image" src="https://github.com/user-attachments/assets/c2cec762-2f84-4843-8f97-9262ede87b12" />


2. **Login**

  <img width="1919" height="1015" alt="image" src="https://github.com/user-attachments/assets/b95a5782-6a55-48c1-bfe9-386bc16bad8b" />
  <img width="1913" height="1008" alt="image" src="https://github.com/user-attachments/assets/78902796-2b22-4e98-8325-efee5231ede4" />
  <img width="1917" height="1016" alt="image" src="https://github.com/user-attachments/assets/3415bae4-5ce2-449d-8f27-cec4ce67e052" />


3. **Create Post**

   <img width="1919" height="1012" alt="image" src="https://github.com/user-attachments/assets/47af11dd-4fac-40d1-9d65-b11ffccb7db5" />
   <img width="1919" height="1012" alt="image" src="https://github.com/user-attachments/assets/0346a3d5-79b2-4c8c-9fdb-9b10f561af77" />
   <img width="1918" height="1014" alt="image" src="https://github.com/user-attachments/assets/67f5786b-656b-4318-afe9-d523f168ec52" />



4. **Get Feed**

   <img width="1919" height="1013" alt="image" src="https://github.com/user-attachments/assets/04e7fa23-74a5-4fdb-af4b-2e381f95c2c3" />
   <img width="1918" height="1016" alt="image" src="https://github.com/user-attachments/assets/e4fef2ab-af20-4aa4-817a-b4a6fbb6f0fc" />

5. **Follow**

   <img width="1919" height="1016" alt="image" src="https://github.com/user-attachments/assets/3bb1c7d1-8f0d-481a-8277-83a12eb97254" />
   <img width="1918" height="1017" alt="image" src="https://github.com/user-attachments/assets/bc7c2113-e96a-4fcb-ba0f-76c26c48f427" />
   <img width="1919" height="1014" alt="image" src="https://github.com/user-attachments/assets/93529327-e97b-4420-aa4b-0fcf14791ab9" />

6. **Unfollow**
   <img width="1913" height="1016" alt="image" src="https://github.com/user-attachments/assets/c8cf7750-e9aa-46d1-917e-94925d6bc941" />
   <img width="1917" height="1014" alt="image" src="https://github.com/user-attachments/assets/5b92ba4b-257f-4247-a3d6-3accd1c5e0f7" />

7. **Suggestion**
   <img width="1919" height="1019" alt="image" src="https://github.com/user-attachments/assets/6fa793c4-707f-42fb-b88e-340294280b95" />

8. **Top User**
   <img width="1919" height="1016" alt="image" src="https://github.com/user-attachments/assets/5f36f264-11a9-418e-a9ad-ba2cbc3550fe" />

9. **Refresh Session**
  <img width="1916" height="1009" alt="image" src="https://github.com/user-attachments/assets/554dd23d-b20f-4426-8cb7-2d839b79c092" />

 

---

## 🧭 Frontend Routing Logic

* **Belum login / token invalid:** redirect ke `/login`
* **Sudah login (verified):** redirect ke `/feeds`
* **Protected route:** dicek melalui middleware frontend (cek `localStorage.token` + verifikasi JWT)

---

## 🧩 Design Notes

* **Fiber** → cepat dan ringan untuk REST API.
* **GORM** → ORM efisien untuk PostgreSQL.
* **JWT Access + Refresh** → sesi login aman & scalable.
* **Next.js App Router** → UI modern, SSR & client-safe routing.
* **TailwindCSS** → styling cepat dan konsisten.

---

## ⚠️ Troubleshooting

| Masalah                       | Solusi                                                     |
| ----------------------------- | --------------------------------------------------------   |
| `401 Unauthorized`            | Token tidak dikirim / kadaluarsa                           |
| doker tidak dapat pull image  | Coba ulangi docker build (mungkin karena masalah jaringan)`|
| `CORS error`                  | Pastikan `CORS_ORIGINS` di backend mengizinkan origin FE   |
| `DB connection refused`       | Gunakan `DB_HOST=postgres` di `.env`, bukan `localhost`    |
| `01-schema.sql` tidak jalan   | Hapus volume: `docker compose down -v` lalu `up --build`   |
| `npm install` error di Docker | Gunakan jaringan stabil / tambahkan mirror registry        |


---

## 🧱 Perintah Umum

```bash
# Build & run
docker compose up --build

# Hentikan container
docker compose down

# Reset DB (hapus volume)
docker compose down -v
```

---

## 🖼️ Tampilan Front-end

**Login Page** <img width="1816" height="878" alt="image" src="https://github.com/user-attachments/assets/57620243-f313-4ab7-a240-cc6a5b72cc11" />


**Dashboard (Feeds)** <img width="1882" height="886" alt="image" src="https://github.com/user-attachments/assets/3798c0d9-7f8d-4450-a76a-e589f0287f84" />
