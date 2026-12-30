---
title: Caching
description: Menyimpan hasil query dan komputasi berat di memori atau file disk dengan TTL di Goigniter.
sidebar:
  badge:
    text: Baru
    variant: tip
---

Goigniter menyediakan library caching seragam (`system/libraries/cache`) dengan driver **Memory** dan **File** yang thread-safe, dukungan kedaluwarsa TTL, serta helper generic yang type-safe — sepenuhnya tanpa dependency eksternal.

## Driver Bawaan

### In-Memory Store (`MemoryStore`)

Cache cepat di dalam memori proses dengan pembersihan otomatis untuk key yang sudah kedaluwarsa:

```go
import (
	"time"
	"github.com/semutdev/goigniter/system/libraries/cache"
)

store := cache.NewMemory(1 * time.Minute) // interval pembersihan otomatis
defer store.Close()
```

### Persistent File Store (`FileStore`)

Menyimpan data berformat JSON ke disk secara atomik dengan nama file di-hash `SHA-256` (aman untuk key apa pun seperti `"users:42/permissions"` dan tetap bertahan setelah restart):

```go
store, err := cache.NewFile("./storage/cache")
if err != nil {
	panic(err)
}
```

Kedua driver mengimplementasikan interface `cache.Store` (`Get`, `Set`, `Delete`, `Has`, `Flush`, `Remember`).

## Operasi Dasar

```go
// Simpan selama 5 menit (isi 0 jika tidak ingin kedaluwarsa)
_ = store.Set("site:tagline", "Cepat seperti Go", 5*time.Minute)

// Cek & ambil nilai
if store.Has("site:tagline") {
	val, ok := store.Get("site:tagline")
	_ = val
	_ = ok
}

// Hapus satu key atau bersihkan seluruh isi cache
_ = store.Delete("site:tagline")
_ = store.Flush()
```

## Helper Type-Safe `RememberAs` & `GetAs`

Gunakan `cache.RememberAs[T]` untuk mengambil dari cache, atau otomatis menjalankan fungsi pengambil data lalu menyimpannya saat cache belum ada — bekerja konsisten baik di `MemoryStore` maupun `FileStore`:

```go
featured, err := cache.RememberAs[[]models.Product](
	store,
	"products:featured",
	10*time.Minute,
	func() ([]models.Product, error) {
		return database.GetAll[models.Product](
			config.DB.Table("products").Where("featured", true).Limit(8),
		)
	},
)
```

Ambil nilai langsung ke tipe struct tanpa callback:

```go
if user, ok := cache.GetAs[models.User](store, "user:42"); ok {
	// user bertipe models.User
}
```

---

Lanjut ke [Email (SMTP)](/id/guide/email) untuk mengirim email transaksional, template HTML, dan lampiran file.
