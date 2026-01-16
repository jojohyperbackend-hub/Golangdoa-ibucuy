# Golangdoa-ibucuy

Project **Golangdoa-ibucuy** adalah  sample project testing dengan **Golang + MariaDB** untuk belajar gimana cara konnek database MariaDB dengan Go

---

## 📌 Spesifikasi Teknis

- Bahasa: **Go (Golang)**
- Database: **MariaDB / MySQL**
- HTTP: **net/http (native)**
- Arsitektur: **MVP (Model–View–Presenter)**
- Framework: ❌ Tidak ada
- Config: **.env (auto-load, tanpa library)**

---

## 📁 Struktur Folder

```
doa-ibucuy/
│
├── .env
├── .gitignore
├── go.mod
├── main.go
│
├── config/
│   └── db.go
│
├── model/
│   └── user.go
│
├── presenter/
│   └── user.go
│
├── view/
│   └── user.go
│
└── api/
    └── route.go
```

---

## 🔄 Alur Aplikasi (Flow MVP)

```
Request
  ↓
api/route.go
  ↓
presenter/user.go
  ↓
model/user.go
  ↓
MariaDB
  ↑
presenter
  ↑
view/user.go
  ↑
Response
```

---

## 🗄️ Cara Membuat Database di MariaDB (HeidiSQL)

### 1️⃣ Buka HeidiSQL
- Login ke MariaDB / MySQL
- Klik **Query**

### 2️⃣ Jalankan Query Berikut (SATU BLOK, LANGSUNG PASTE)

```sql
CREATE DATABASE IF NOT EXISTS doa_ibucuy
CHARACTER SET utf8mb4
COLLATE utf8mb4_unicode_ci;

USE doa_ibucuy;

CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO users (name) VALUES
('Ibu'),
('Cuy'),
('Doa Anak');
```

📌 **PENTING:**
- Nama database di atas adalah `doa_ibucuy`
- Nama ini **HARUS SAMA** dengan `DB_NAME` di file `.env`

---

## ⚙️ Konfigurasi `.env`

Buat file `.env` di root project:

```
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASS=
DB_NAME=Nama_database

# App configuration (opsional)
APP_PORT=8080
```

### ⚠️ Catatan Penting (WAJIB DIBACA)

- **DB_NAME**
  - Harus **SAMA PERSIS** dengan nama database yang dibuat di HeidiSQL
  - Contoh:
    ```
    CREATE DATABASE doa_ibucuy;
    DB_NAME=doa_ibucuy
    ```

- **DB_PASS**
  - Kalau database **pakai password**, isi sesuai password MariaDB
  - Kalau **tidak pakai password**, biarkan kosong:
    ```
    DB_PASS=
    ```

- **JANGAN ADA SPASI**
  - ❌ `DB_HOST = 127.0.0.1`
  - ✅ `DB_HOST=127.0.0.1`

---

## 📥 Cara Git Clone Project

```bash
git clone https://github.com/jojohyperbackend-hub/Golangdoa-ibucuy.git
cd Golangdoa-ibucuy
```

> Setelah clone, **WAJIB buat file `.env` sendiri** karena `.env` tidak ikut di repository (demi keamanan).

---

## 📦 Install Dependency

```bash
go mod tidy
go get github.com/go-sql-driver/mysql
```

---

## ▶️ Cara Menjalankan Aplikasi

```bash
go run main.go
```

Jika sukses, akan muncul:
```
🚀 doa-ibucuy running on port 8080
```

---

## 🧪 Testing Endpoint

### Health Check
```
GET http://localhost:8080/ping
```
Response:
```json
{"status":"ok","app":"doa-ibucuy"}
```

### Ambil Data User
```
GET http://localhost:8080/users
```
Response:
```json
[
  {"ID":1,"Name":"Ibu"},
  {"ID":2,"Name":"Cuy"},
  {"ID":3,"Name":"Doa Anak"}
]
```

---

## 🔒 Keamanan

- File `.env` **tidak di-commit** ke GitHub
- Semua credential aman di local
- Gunakan `.env.example` jika perlu

---

## ✅ Kesimpulan

Project **Golangdoa-ibucuy** cocok untuk:
- Belajar Golang + MariaDB
- Test koneksi database
- Contoh arsitektur MVP sederhana
- Base project API tanpa framework

---

🚀 Selamat nyoba cuy ini langsung bisa di run

