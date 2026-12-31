---
title: Mengapa Goigniter?
description: Framework web MVC untuk Go yang ramah AI, mudah dibaca manusia, dan dibangun di atas net/http stdlib.
sidebar:
  order: 1
---

Go adalah bahasa yang sangat kuat untuk aplikasi web: hasil kompilasinya berupa satu file binary yang ringkas, sanggup menangani ribuan request paralel dengan konsumsi RAM kecil, dan memiliki `net/http` standard library yang matang.

Namun di ekosistem Go, developer sering dihadapkan pada dua ekstrem:
- **Micro-router polosan**, di mana setiap project harus merakit ulang struktur folder, validasi, pembaca `.env`, session, dan koneksi database sendiri-sendiri.
- **Stack berbasis ORM berat**, di mana abstraksi berlapis sering menyulitkan debugging saat query mulai kompleks.

Goigniter hadir di titik tengah yang ideal: **framework MVC lengkap (*batteries-included*) di atas `net/http` yang ramah AI sekaligus jernih untuk dikoding manual**.

## Dirancang untuk Kolaborasi Programmer & AI

Saat ini banyak project dimulai atau dipercepat bersama AI coding agent, lalu dilanjutkan, di-debug, dan dirawat secara manual oleh tim developer. Arsitektur Goigniter sengaja dirancang agar unggul di kedua sisi tersebut:

1. **Struktur MVC Baku = Minim Halusinasi bagi AI** — Karena posisi `controllers/`, `models/`, `views/`, dan `migrations/` sudah terstandar dengan tipe statis Go, AI tidak perlu menebak arsitektur project dan setiap kesalahan tipe langsung tertangkap oleh compiler Go.
2. **Kode Eksplisit Tanpa *Magic* ORM = Nyaman Dilanjutkan Manual** — Goigniter memadukan struct Go biasa dengan **Fluent SQL Query Builder** (`db.Table("users").Where(...)`). Alur datanya lurus dan transparan sehingga programmer bisa langsung paham serta melanjutkan koding manual kapan saja.
3. **Single-Binary Siap Deploy** — Tanpa ketergantungan HTTP eksternal dan seluruh driver database pure-Go (`CGO_ENABLED=0`), aplikasi mudah di-build dan dijalankan di VPS hemat maupun container.

> Terinspirasi dari kepraktisan pola MVC klasik seperti CodeIgniter dan Laravel, Goigniter dirancang ulang secara native untuk model konkurensi Go, keamanan tipe statis, dan kemudahan deploy satu binary.

## Fitur Utama Goigniter

- **Radix Router & AutoRoute** — dukung route REST eksplisit berkecepatan mikrodetik maupun auto-routing controller berbasis konvensi
- **Fluent SQL Query Builder** — method-chaining SQL yang eksplisit dengan Go generics (`GetAll[T]`, `FirstOf[T]`), tanpa ORM
- **Driver Database Pure-Go** — **SQLite**, **MySQL**, dan **PostgreSQL** (rebinding `$1, $2` & `RETURNING id`) langsung siap pakai tanpa CGO
- **Database Migrations** — manajemen versi skema SQL & Go (`up`, `rollback`, `reset`, `status`)
- **Request & Struct Validation** — validasi form HTML, query parameter, dan struct JSON tanpa dependency eksternal
- **Pagination** — terintegrasi langsung dengan Query Builder lengkap dengan metadata JSON & link HTML/HTMX
- **Central Config & `.env`** — pembaca `.env` dan konfigurasi terpusat bawaan
- **Template Engine** — `html/template` dengan hot reload, layout, dan helper URL/formatting
- **Keamanan & Session** — proteksi CSRF, Security Headers, serta session cookie terenkripsi (`HMAC-SHA256` + `AES-256-GCM`)
- **Production Runtime** — graceful shutdown `SIGINT`/`SIGTERM`, `HTTPError` handler terpusat (JSON/HTML), dan structured logging `slog`
- **Email, Cache & Upload** — pure-Go `SMTPMailer` + `MemoryMailer`, Memory & File cache yang thread-safe, serta upload tervalidasi MIME + image processing
- **CLI & Legacy Migration Toolkit** — `goigniter new`, `make:*`, `migrate*`, ditambah toolkit agentic opsional untuk memigrasi project CodeIgniter 3 lama

## Cocok Untuk Siapa?

Goigniter sangat cocok jika:
- Kamu menginginkan struktur MVC di Go yang rapi, nyaman ditulis manual, sekaligus akurat saat dibantu AI
- Kamu lebih menyukai kendali SQL / Query Builder yang eksplisit dibanding ORM berat
- Kamu familiar dengan alur kerja MVC (seperti CodeIgniter atau Laravel) dan ingin beralih ke performa binary Go tanpa kurva belajar yang berbelit
- Kamu butuh aplikasi web cepat dan hemat memori yang mudah di-deploy ke server

---

Siap memulai? Lanjut ke [Instalasi](/id/guide/02-installation).
