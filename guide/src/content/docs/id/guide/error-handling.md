---
title: Error Handling & Shutdown
description: Penanganan error HTTP terpusat, negosiasi konten JSON/HTML, dan graceful shutdown server di Goigniter.
sidebar:
  badge:
    text: Baru
    variant: tip
---

Goigniter menyediakan sistem penanganan error terpusat (`core.ErrorHandler` dan `core.HTTPError`) beserta dukungan graceful shutdown bawaan (`app.RunGraceful` dan `app.Shutdown`) agar aman saat restart maupun deploy ke container/VPS.

## Mengembalikan `HTTPError` dari Handler

Kembalikan `core.NewHTTPError(code, message)` atau `core.WrapHTTPError(code, cause, message)` dari route handler maupun method controller:

```go
app.GET("/orders/:id", func(c *core.Context) error {
	id, err := c.ParamInt("id")
	if err != nil || id <= 0 {
		return core.NewHTTPError(http.StatusBadRequest, "ID pesanan tidak valid")
	}

	order, err := models.FindOrderByID(config.DB, int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return core.NewHTTPError(http.StatusNotFound, "Pesanan tidak ditemukan")
	}
	if err != nil {
		// Penyebab internal dicatat di log server, tidak pernah bocor ke client di production!
		return core.WrapHTTPError(http.StatusInternalServerError, err, "Gagal memuat pesanan")
	}

	return c.JSON(http.StatusOK, order)
})
```

Kamu juga bisa langsung me-return `validation.Errors` dari handler — Goigniter otomatis memformatnya menjadi status `422 Unprocessable Entity`!

## Negosiasi Konten Otomatis & Keamanan Production

`core.DefaultErrorHandler` otomatis memeriksa header `Accept` dan `Content-Type` dari client:
- **Client JSON** (`Accept: application/json` atau `Content-Type: application/json`): menerima JSON `{"error": "...", "errors": ...}`.
- **Browser HTML** (`Accept: text/html`): menerima halaman error HTML yang aman dari XSS.
- **Client HTTP biasa**: menerima teks `text/plain`.

Saat `app.SetDebug(false)` aktif (default, dan otomatis aktif saat `APP_ENV=production`), detail error internal `5xx` (seperti pesan SQL, kredensial, atau path file) **tidak pernah dikirim ke client**, melainkan hanya dicatat di sisi server.

## Custom Error Handler

Pasang error handler kustom (misalnya untuk merender template `views/errors/404.html` milik aplikasimu):

```go
app.SetErrorHandler(func(c *core.Context, err error) {
	if c.Written() {
		return
	}
	code := core.StatusFromError(err)
	if c.WantsJSON() {
		core.DefaultErrorHandler(c, err)
		return
	}
	if code == http.StatusNotFound {
		_ = c.ViewWithCode(http.StatusNotFound, "errors/404", core.Map{"Title": "Halaman Tidak Ditemukan"})
		return
	}
	core.DefaultErrorHandler(c, err)
})
```

## Graceful Shutdown

Gunakan `app.RunGraceful(addr, timeout...)` di `main.go` untuk menangkap sinyal `SIGINT` (`Ctrl+C`) dan `SIGTERM` (`docker stop`, Kubernetes, systemd) lalu menyelesaikan semua request yang sedang berjalan sebelum server berhenti (default timeout `10s`):

```go
// Menunggu request aktif selesai maksimal 15 detik saat SIGINT/SIGTERM, lalu keluar bersih
if err := app.RunGraceful(cfg.Port(), 15*time.Second); err != nil {
	log.Fatal(err)
}
```

Untuk penghentian secara programatik atau integrasi lifecycle kustom, gunakan `app.Shutdown(ctx)` atau `app.RunServerGraceful(ctx, srv, timeout)`.

---

Lanjut ke [Structured Logging](/id/guide/logging) untuk pencatatan log aplikasi dalam format teks maupun JSON.
