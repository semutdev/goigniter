---
title: Agentic Migration
description: Migrate CodeIgniter 3 projects to Goigniter using AI agents and deterministic helper tools.
sidebar:
  order: 11
---

Goigniter includes an agentic skill (`skills/ci3-to-goigniter`) for migrating legacy PHP CodeIgniter 3 applications to Goigniter with minimal token usage and zero API hallucination. It combines deterministic Go CLI helper scripts with an exhaustive CI3-to-Goigniter mapping reference for AI coding agents (Claude Code, Codex, Antigravity).

## Installation

Clone or download the `skills/ci3-to-goigniter` directory and register it with your AI coding agent:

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

After installation, ask your AI agent:
> "Use the `ci3-to-goigniter` skill to migrate `/path/to/ci3-app` into `./myapp`"

## Migration Workflow

The skill follows a 6-phase workflow:

| Phase | Description |
|-------|-------------|
| 1. Discovery & Inventory | Scan the CI3 codebase structure and produce a migration checklist |
| 2. Schema & Models | Convert SQL schemas and CI3 models to Go structs & Query Builder functions |
| 3. Views & Assets | Convert PHP view templates (`.php`) to Go `html/template` files (`.html`) |
| 4. Controllers & Logic | Port CI3 controllers, validation rules, and session workflows |
| 5. Routes & Middleware | Configure `AutoRoute` / explicit routes, CSRF, sessions, and security headers |
| 6. Verification & Test | Compile, run database migrations, and verify endpoints |

## Migration Mapping

### Controllers & Sessions

| CI3 | Goigniter |
|-----|-----------|
| `application/controllers/` | `application/controllers/` |
| `$this->load->view('home', $data)` | `w.Ctx.View("home", core.Map{...})` |
| `$this->input->post('name')` | `w.Ctx.FormValue("name")` |
| `$this->input->get('q')` | `w.Ctx.Query("q")` |
| `$this->uri->segment(3)` | `w.Ctx.Param("id")` |
| `$this->session->userdata('user_id')` | `session.Get(w.Ctx).GetString("user_id")` |
| `$this->session->set_flashdata('ok', 'Saved')` | `session.SetFlash(w.Ctx, "ok", "Saved")` |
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

## Zero-Token CLI Helper Toolkit

Inside the Goigniter repository, `skills/ci3-to-goigniter` ships deterministic Go CLI tools that handle mechanical inspection and transpilation without spending LLM tokens:

```bash
# 1. Inspect a legacy CI3 project and generate an inventory report
go run ./skills/ci3-to-goigniter inspect -h

# 2. Generate Go model structs and Query Builder helpers from SQL DDL
go run ./skills/ci3-to-goigniter sql2struct -h

# 3. Transpile CI3 PHP view files (.php) into Go html/template (.html)
go run ./skills/ci3-to-goigniter view2gotpl -h
```

## Important Notes

- The migration toolkit accelerates mechanical translation, while manual review remains essential for business rules and authorization checks.
- Legacy MD5/SHA1 password hashes in older CI3 apps should be upgraded to `bcrypt` (`golang.org/x/crypto/bcrypt`) during login re-hashing.
- Test all migrated endpoints, CSRF-protected forms, and SQL migrations thoroughly before production deployment.
