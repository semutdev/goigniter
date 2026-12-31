---
title: Agentic Migration
description: Migrasi project CodeIgniter 3 ke Goigniter menggunakan AI agent dan CLI helper deterministik.
sidebar:
  order: 11
---

Goigniter menyertakan skill agentic (`skills/ci3-to-goigniter`) untuk memigrasi aplikasi PHP CodeIgniter 3 ke Goigniter secara sistematis, hemat token, dan bebas halusinasi API. Skill ini menggabungkan CLI helper Go deterministik dengan referensi pemetaan API lengkap untuk AI coding agent (Claude Code, Codex, Antigravity).

## Instalasi

Clone atau salin direktori `skills/ci3-to-goigniter` lalu daftarkan ke AI coding agent yang kamu gunakan:

### Claude Code

```bash
mkdir -p ~/.claude/skills
ln -s /path/to/goigniter/skills/ci3-to-goigniter ~/.claude/skills/ci3-to-goigniter
```

### Codex / Agent Workspaces

```bash
mkdir -p ~/.agents/skills
ln -s /path/to/goigniter/skills/ci3-to-goigniter ~/.agents/skills/ci3-to-goigniter
```

### Antigravity / Gemini CLI

```bash
mkdir -p ~/.gemini/antigravity-cli/skills
ln -s /path/to/goigniter/skills/ci3-to-goigniter ~/.gemini/antigravity-cli/skills/ci3-to-goigniter
```

Setelah terpasang, instruksikan AI agent kamu:
> "Gunakan skill `ci3-to-goigniter` untuk memigrasi `/path/to/ci3-app` ke `./myapp`"

## Workflow Migrasi

Skill mengikuti prosedur 6 fase berurutan:

| Fase | Deskripsi |
|------|-----------|
| 1. Discovery & Inventory | Scan struktur kode CI3 dan buat daftar inventaris migrasi |
| 2. Schema & Models | Konversi skema SQL dan model CI3 ke struct Go & fungsi Query Builder |
| 3. Views & Assets | Konversi template PHP (`.php`) ke Go `html/template` (`.html`) |
| 4. Controllers & Logic | Porting controller CI3, aturan validasi, dan alur session |
| 5. Routes & Middleware | Atur `AutoRoute` / route eksplisit, CSRF, session, dan security headers |
| 6. Verification & Test | Kompilasi, jalankan migrasi database, dan uji seluruh endpoint |

## Pemetaan Migrasi

### Controllers & Sessions

| CI3 | Goigniter |
|-----|-----------|
| `application/controllers/` | `application/controllers/` |
| `$this->load->view('home', $data)` | `w.Ctx.View("home", core.Map{...})` |
| `$this->input->post('name')` | `w.Ctx.FormValue("name")` |
| `$this->input->get('q')` | `w.Ctx.Query("q")` |
| `$this->uri->segment(3)` | `w.Ctx.Param("id")` |
| `$this->session->userdata('user_id')` | `session.Get(w.Ctx).GetString("user_id")` |
| `$this->session->set_flashdata('ok', 'Tersimpan')` | `session.SetFlash(w.Ctx, "ok", "Tersimpan")` |
| `redirect('/login')` | `w.Ctx.Redirect(302, "/login")` |

### Models & Query Builder

| CI3 | Goigniter |
|-----|-----------|
| `$this->db->get('users')` | `db.Table("users").Get(&users)` |
| `$this->db->get_where('users', ['id' => $id])` | `db.Table("users").Where("id", id).First(&user)` |
| `$this->db->like('name', $q)` | `db.Table("users").Like("name", q).Get(&users)` |
| `$this->db->insert('users', $data)` | `db.Table("users").Insert(data)` |
| `$this->db->update('users', $data, ['id' => $id])` | `db.Table("users").Where("id", id).Update(data)` |
| `$this->db->delete('users', ['id' => $id])` | `db.Table("users").Where("id", id).Delete()` |
| `$this->db->query($sql, $binds)` | `db.Query(sql, binds...).Get(&rows)` |

### Views (`html/template`)

| CI3 | Goigniter |
|-----|-----------|
| `<?= $title ?>` | `{{ .Title }}` |
| `<?php foreach ($items as $item): ?>` | `{{ range .Items }}` |
| `<?php if ($cond): ?>` | `{{ if .Cond }}` |
| `<?= base_url('css/app.css') ?>` | `{{ base_url "css/app.css" }}` |
| `<?= site_url('users') ?>` | `{{ site_url "users" }}` |

## CLI Helper Toolkit (Hemat Token)

Di dalam repositori Goigniter, `skills/ci3-to-goigniter` menyediakan CLI helper berbasis Go untuk menangani inspeksi dan transpilasi mekanis tanpa menghabiskan token LLM:

```bash
# 1. Analisis struktur project CI3 lama & buat laporan inventaris
go run ./skills/ci3-to-goigniter inspect -h

# 2. Konversi DDL SQL menjadi struct model Go & helper Query Builder
go run ./skills/ci3-to-goigniter sql2struct -h

# 3. Transpilasi file view PHP CI3 (.php) menjadi Go html/template (.html)
go run ./skills/ci3-to-goigniter view2gotpl -h
```

## Catatan Penting

- Toolkit migrasi mempercepat konversi mekanis, namun review manual tetap wajib dilakukan untuk logika bisnis dan otorisasi.
- Hash password lama berbasis MD5/SHA1 pada aplikasi CI3 lawas sebaiknya di-upgrade bertahap ke `bcrypt` (`golang.org/x/crypto/bcrypt`).
- Uji seluruh endpoint, form berproteksi CSRF, dan migrasi SQL secara menyeluruh sebelum deploy ke production.
