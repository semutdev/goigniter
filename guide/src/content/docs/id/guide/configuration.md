---
title: Konfigurasi & .env
description: Memuat file .env dan membaca nilai konfigurasi bertipe di Goigniter.
sidebar:
  badge:
    text: Baru
    variant: tip
---

Goigniter menyertakan pembaca `.env` dan pengelola konfigurasi bawaan yang thread-safe di `system/core` **tanpa dependency eksternal** (tidak perlu `godotenv` lagi).

## Quick Start

Panggil `core.LoadConfig()` di awal `main.go`:

```go
package main

import (
	"log"

	"github.com/semutdev/goigniter/system/core"
)

func main() {
	cfg, err := core.LoadConfig()
	if err != nil {
		log.Fatalf("Gagal memuat konfigurasi: %v", err)
	}

	app := core.New()
	app.SetConfig(cfg)
	app.SetDebug(cfg.Debug())

	log.Fatal(app.Run(cfg.Port()))
}
```

### Cara Kerja Pememuatan `.env`

- **Aman di production tanpa file `.env`**: Memanggil `core.LoadConfig()` atau `core.LoadEnv()` tanpa argumen akan membaca `.env` jika ada, dan tetap lanjut tanpa error jika file tidak ditemukan (cocok untuk container Docker/VPS yang hanya memakai environment variable OS).
- **Environment OS selalu menang**: `LoadConfig()` dan `LoadEnv()` tidak menimpa variabel yang sudah diset di OS. Gunakan `core.OverloadEnv()` jika ingin nilai file menimpa environment OS.
- **Multi-file**: Kamu bisa memberikan beberapa path seperti `core.LoadConfig(".env.local", ".env")`. Jika nama file diberikan secara eksplisit tetapi tidak ditemukan, fungsi akan mengembalikan error.

## Sintaks `.env`

Parser bawaan (`core.ParseEnv`) mendukung konvensi `.env` standar:

```bash
# Komentar dan baris kosong
APP_ENV=development
APP_PORT=:8080
export APP_URL=http://localhost:8080

# Nilai dengan tanda kutip
APP_NAME="Aplikasi GoIgniter\nPanel Admin"
RAW_SECRET='nilai literal # bukan komentar'

# Komentar inline pada nilai tanpa kutip
MAX_UPLOAD_MB=10 # batas ukuran upload
FEATURE_REGISTRATION=true
REQUEST_TIMEOUT=30s
ALLOWED_ORIGINS=https://app.example.com, https://admin.example.com
```

## Typed Accessors

Baca nilai konfigurasi langsung sesuai tipe data dengan nilai default opsional:

```go
appName := cfg.String("APP_NAME", "GoIgniter")
maxItems := cfg.Int("MAX_UPLOAD_MB", 5)
maxBytes := cfg.Int64("MAX_BODY_BYTES", 32<<20)
taxRate := cfg.Float64("TAX_RATE", 0.11)
canRegister := cfg.Bool("FEATURE_REGISTRATION", false)
timeout := cfg.Duration("REQUEST_TIMEOUT", 15*time.Second)
origins := cfg.Strings("ALLOWED_ORIGINS", ",")
```

- **`Bool`** mengenali `true`/`false`, `1`/`0`, `yes`/`no`, dan `on`/`off` (case-insensitive).
- **`Duration`** menerima format durasi Go (`"500ms"`, `"30s"`, `"5m"`) maupun angka detik biasa (`"30"` → `30s`).
- **`Set(key, value)`** menyimpan override di memori (berguna saat unit testing bersama `core.NewConfig(map[string]string{...})`).
- **`core.Env("KEY", "default")`** tersedia sebagai shortcut cepat ke `core.DefaultConfig()`.

## Helper Standar Aplikasi & Database

`core.Config` menstandarkan variabel environment utama GoIgniter:

| Variabel | Helper | Perilaku |
|---|---|---|
| `APP_ENV` | `cfg.Env()` | Dinormalisasi menjadi `"development"`, `"production"` (`prod`/`production`), atau `"test"` (`test`/`testing`) |
| `APP_ENV` | `cfg.IsDevelopment()` / `cfg.IsProduction()` / `cfg.IsTest()` | Pengecekan mode aplikasi (tersedia juga di `app.IsProduction()`, dll.) |
| `APP_DEBUG` | `cfg.Debug()` | Mengikuti `APP_DEBUG` jika diset; jika kosong otomatis `true` di non-production dan `false` di production |
| `APP_PORT` | `cfg.Port()` | Default `":8080"`; angka tanpa titik dua seperti `"8080"` otomatis diubah menjadi `":8080"` |
| `APP_URL` | `cfg.AppURL()` | Default `"http://localhost" + cfg.Port()` |
| `APP_KEY` | `cfg.AppKey()` | Secret key untuk signing & enkripsi session |
| `DB_DRIVER` | `cfg.DBDriver()` | Nama driver database lowercase, default `"sqlite"` |
| `DB_DSN` | `cfg.DBDSN()` | Mengambil `DB_DSN`, atau merakit DSN otomatis dari `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`/`DB_PASS`, `DB_NAME` (atau `"./app.db"` untuk SQLite) |

---

Lanjut ke [Routing](/id/guide/03-routing) untuk mempelajari pemetaan URL ke handler dan controller.
