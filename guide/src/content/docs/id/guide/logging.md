---
title: Structured Logging
description: Pencatatan log aplikasi dan HTTP request terstruktur dengan level dan format JSON/teks di Goigniter.
sidebar:
  badge:
    text: Baru
    variant: tip
---

Goigniter menyertakan library structured logging tanpa dependency eksternal (`system/libraries/log`) di atas `log/slog` stdlib Go, lengkap dengan pengaturan level dinamis (`DEBUG`, `INFO`, `WARN`, `ERROR`) serta pilihan output `text` atau `json`.

## Konfigurasi lewat `.env`

Inisialisasi logger default langsung dari `core.Config`:

```bash
# .env
LOG_LEVEL=info   # debug, info, warn, error
LOG_FORMAT=json  # text atau json
```

> Bila `LOG_LEVEL` / `LOG_FORMAT` tidak diset, `InitFromAppConfig(cfg)` otomatis memakai `debug` + `text` saat development dan `info` + `json` saat production (`APP_ENV=production`).

```go
import (
	"github.com/semutdev/goigniter/system/core"
	giLog "github.com/semutdev/goigniter/system/libraries/log"
	"github.com/semutdev/goigniter/system/middleware"
)

func main() {
	cfg, _ := core.LoadConfig()
	logger := giLog.InitFromAppConfig(cfg)

	app := core.New()
	app.Use(middleware.StructuredLogger(logger))
	// ...
}
```

## Mencatat Log di Kode Aplikasi

Sertakan pasangan key-value terstruktur setelah pesan log:

```go
giLog.Debug("cache miss", "key", "product:42")
giLog.Info("pesanan dibuat", "order_id", 1084, "user_id", 7, "total", 149000)
giLog.Warn("API eksternal lambat", "provider", "kurir", "duration_ms", 1840)
giLog.Error("webhook pembayaran gagal", "err", err, "invoice", "INV-2026-99")
```

Buat child logger dengan atribut bawaan memakai `.With(...)` dan ubah level secara dinamis saat runtime dengan `.SetLevel(...)`:

```go
billingLog := giLog.With("module", "billing", "env", cfg.Env())
billingLog.Info("invoice terbit", "invoice_id", 501)

// Aktifkan level debug tanpa perlu restart server
giLog.Default().SetLevel("debug")
```

## Menulis Log ke File

Gunakan `log.NewFile(path, cfg)` untuk menyimpan log terstruktur ke file di disk:

```go
fileLog, fileHandle, err := giLog.NewFile("./storage/logs/app.log", giLog.Config{
	Level:  "info",
	Format: giLog.FormatJSON,
})
if err != nil {
	panic(err)
}
defer fileHandle.Close()

fileLog.Info("worker berjalan", "pid", os.Getpid())
```

---

Lanjut ke [Validasi](/id/guide/validation) untuk memvalidasi form HTML, query parameter, dan JSON request.
