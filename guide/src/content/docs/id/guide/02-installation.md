---
title: Instalasi
description: Cara menginstall dan memulai project Goigniter.
sidebar:
  order: 2
---

## Prasyarat

[Go](https://go.dev/dl/) 1.24 atau lebih baru. Tidak perlu yang lain: tanpa C compiler, tanpa Node, tanpa server database (SQLite sudah termasuk).

```bash
go version
```

## Membuat Project

```bash
go install github.com/semutdev/goigniter/cmd/goigniter@latest
goigniter new myapp
cd myapp
go run .
```

Buka http://localhost:8080 dan login sebagai `admin@admin.com`. Saat pertama kali dijalankan, password admin ditampilkan di console:

```
Admin account created: admin@admin.com / 3f9c2a7b1e04d6c8a2 (shown only once, change it after logging in)
```

Migrasi SQL di `database/migrations/` dan data seed awal otomatis dijalankan saat aplikasi start (dan bisa dikelola lewat `goigniter make:migration` serta `goigniter migrate`).

:::tip[`goigniter` tidak ditemukan atau tidak dikenali?]
`go install` menaruh binary di `$(go env GOPATH)/bin` (di Windows biasanya `%USERPROFILE%\go\bin`), dan folder itu belum tentu ada di `PATH`. Tambahkan sekali saja, lalu buka terminal baru.

Windows (PowerShell):

```powershell
[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path','User') + ";$(go env GOPATH)\bin", 'User')
```

macOS / Linux (tambahkan baris ini ke `~/.bashrc` atau `~/.zshrc`):

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Atau jalankan CLI tanpa install:

```bash
go run github.com/semutdev/goigniter/cmd/goigniter@latest new myapp
```
:::

### Memakai MySQL atau PostgreSQL

Default-nya SQLite. Untuk MySQL atau PostgreSQL, berikan detail koneksinya (database harus sudah dibuat):

```bash
goigniter new myapp --db=mysql --db-user=root --db-pass=rahasia --db-name=myapp
goigniter new myapp --db=postgres --db-user=postgres --db-pass=rahasia --db-name=myapp
```

Semua opsi: `goigniter help`. Database bisa diganti kapan saja di `.env` (`DB_DRIVER`, `DB_DSN`).

## Struktur Folder

```
myapp/
├── application/
│   ├── config/         # Koneksi database
│   ├── controllers/    # Controller kamu (admin/ berisi panel admin)
│   ├── libs/           # Kode bersama, mis. autentikasi
│   ├── models/         # Model & query database (Query Builder)
│   └── views/          # Template HTML
├── database/
│   ├── migrations/     # File migrasi SQL berversi
│   └── seed.go         # Runner migrasi & data seed awal
├── public/             # File statis, disajikan di /static/
├── .env                # Konfigurasi (APP_KEY, database, akun admin)
├── go.mod
└── main.go             # Entry point
```

Aplikasi yang dihasilkan sudah berisi halaman login dan panel admin dengan dashboard, manajemen user, dan settings. Pakai sebagai titik awal, atau hapus bagian yang tidak diperlukan.

## Hello World

Tambah route baru di `main.go`, sebelum `app.Run`:

```go
app.GET("/hello", func(c *core.Context) error {
    return c.JSON(200, core.Map{
        "message": "Hello World!",
    })
})
```

Restart server dan buka http://localhost:8080/hello.

## Hot Reload (Opsional)

Template sudah otomatis di-reload setiap request saat development. Agar server juga restart saat kode Go berubah, gunakan [Air](https://github.com/air-verse/air):

```bash
go install github.com/air-verse/air@latest
air
```

---

Lanjut ke [Konfigurasi & .env](/id/guide/configuration) untuk mengatur konfigurasi aplikasi dan environment variable.

Migrasi dari CodeIgniter 3? Lihat [Agentic Migration](/id/guide/11-agentic) untuk migrasi otomatis dengan AI.
