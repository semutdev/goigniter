---
title: Installation
description: Install Goigniter and start a new project.
sidebar:
  order: 2
---

## Prerequisites

[Go](https://go.dev/dl/) 1.24 or newer. Nothing else: no C compiler, no Node, no database server (SQLite is built in).

```bash
go version
```

## Create a Project

```bash
go install github.com/semutdev/goigniter/cmd/goigniter@latest
goigniter new myapp
cd myapp
go run .
```

Open http://localhost:8080 and log in as `admin@admin.com`. On the first run the console prints the admin password:

```
Admin account created: admin@admin.com / 3f9c2a7b1e04d6c8a2 (shown only once, change it after logging in)
```

Pending SQL migrations in `database/migrations/` and initial seed data run automatically on startup (and can also be managed with `goigniter make:migration` and `goigniter migrate`).

:::tip[`goigniter` not found or not recognized?]
`go install` puts the binary in `$(go env GOPATH)/bin` (on Windows usually `%USERPROFILE%\go\bin`), and that folder is not always on your `PATH`. Add it once, then open a new terminal.

Windows (PowerShell):

```powershell
[Environment]::SetEnvironmentVariable('Path', [Environment]::GetEnvironmentVariable('Path','User') + ";$(go env GOPATH)\bin", 'User')
```

macOS / Linux (add the line to `~/.bashrc` or `~/.zshrc`):

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

Or run the CLI without installing it:

```bash
go run github.com/semutdev/goigniter/cmd/goigniter@latest new myapp
```
:::

### Using MySQL or PostgreSQL

SQLite is the default. For MySQL or PostgreSQL, pass the connection details (the database must already exist):

```bash
goigniter new myapp --db=mysql --db-user=root --db-pass=secret --db-name=myapp
goigniter new myapp --db=postgres --db-user=postgres --db-pass=secret --db-name=myapp
```

All options: `goigniter help`. You can change the database later in `.env` (`DB_DRIVER`, `DB_DSN`).

## Project Structure

```
myapp/
├── application/
│   ├── config/         # Database connection
│   ├── controllers/    # Your controllers (admin/ holds the admin panel)
│   ├── libs/           # Shared code, e.g. authentication
│   ├── models/         # Models & database queries (Query Builder)
│   └── views/          # HTML templates
├── database/
│   ├── migrations/     # Versioned SQL migrations
│   └── seed.go         # Migration runner & first-run seed data
├── public/             # Static files, served at /static/
├── .env                # Configuration (APP_KEY, database, admin account)
├── go.mod
└── main.go             # Entry point
```

The generated app includes a login page and an admin panel with a dashboard, user management and settings. Use it as a starting point or delete what you don't need.

## Hello World

Add a new route in `main.go`, before `app.Run`:

```go
app.GET("/hello", func(c *core.Context) error {
    return c.JSON(200, core.Map{
        "message": "Hello World!",
    })
})
```

Restart the server and visit http://localhost:8080/hello.

## Hot Reload (Optional)

Templates already reload on every request in development. To also restart on Go code changes, use [Air](https://github.com/air-verse/air):

```bash
go install github.com/air-verse/air@latest
air
```

---

Next: [Configuration & .env](/en/guide/configuration) to configure your application and environment variables.

Migrating from CodeIgniter 3? Check [Agentic Migration](/en/guide/11-agentic) for automated migration with AI assistance.
