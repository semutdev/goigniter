---
title: Upload Library
description: Upload file aman dengan validasi MIME dan pemrosesan gambar pure-Go di Goigniter.
sidebar:
  order: 10
---

Paket `system/libraries/upload` menangani upload file multipart lengkap dengan deteksi MIME dari isi byte file, daftar blokir ekstensi berbahaya, proteksi path traversal, serta manipulasi gambar pure-Go (`CatmullRom` scaling).

## Mengunggah File

Konfigurasikan `upload.New(upload.Config{...})` lalu panggil `uploader.Do(fieldName, c.Request)`:

```go
package controllers

import (
	"net/http"

	"github.com/semutdev/goigniter/system/core"
	"github.com/semutdev/goigniter/system/libraries/upload"
)

func (p *Products) UploadImage() error {
	uploader := upload.New(upload.Config{
		UploadPath:   "./public/uploads/products",
		AllowedTypes: "jpg|jpeg|png|gif", // wajib diisi!
		MaxSize:      2048,               // ukuran maksimal dalam KB (2 MB)
		FileName:     "random",           // "random", "timestamp", "original", atau nama kustom
		CreateDirs:   true,
	})

	res, err := uploader.Do("image", p.Ctx.Request)
	if err != nil {
		return core.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	return p.Ctx.JSON(http.StatusOK, core.Map{
		"file_name":     res.FileName,
		"original_name": res.OriginalName,
		"file_path":     res.FilePath,
		"file_size":     res.FileSize,
		"mime_type":     res.FileType,
		"is_image":      res.IsImage,
		"width":         res.ImageWidth,
		"height":        res.ImageHeight,
	})
}
```

:::caution[Jaminan Keamanan Upload]
File yang disimpan di dalam `public/` disajikan dari domain aplikasimu sendiri. Oleh karena itu Goigniter:
- Mewajibkan `AllowedTypes` diisi secara eksplisit (`ErrNoAllowedTypes` jika kosong).
- Selalu menolak file yang dieksekusi browser (`html`, `svg`, `js`, `php`, dll.) meskipun dimasukkan ke `AllowedTypes` untuk mencegah stored XSS.
- Memastikan magic bytes file cocok dengan ekstensinya (`ErrMimeMismatch`) serta menolak double extension, null-byte, dan path traversal.
- Menyarankan `FileName: "random"` agar nama file tidak bisa ditebak atau saling menimpa.
:::

## Pemrosesan Gambar (`ImageProcessor`)

Lakukan resize, fit, center-fill, crop, rotasi, atau pembuatan thumbnail sepenuhnya dalam pure Go (tanpa ImageMagick/CGO, serta terlindungi dari image bomb lewat `MaxPixels`):

```go
proc := upload.NewImageProcessor(upload.ImageConfig{
	Source:              res.FilePath,
	Destination:         res.FilePath, // kosong atau sama = timpa file sumber
	Width:               1200,
	Height:              800,
	Quality:             85,
	MaintainAspectRatio: true,
	CreateThumbnail:     true,
	ThumbnailPrefix:     "thumb_",
	ThumbnailWidth:      200,
	ThumbnailHeight:     200,
})

// Resize kualitas tinggi (+ otomatis membuat thumb_<namafile> jika CreateThumbnail: true)
if err := proc.Resize(); err != nil {
	return err
}
```

Operasi lainnya pada `*upload.ImageProcessor`:

```go
// Resize & center-crop agar pas memenuhi ukuran Width x Height
err := proc.Fill()

// Crop area spesifik (x, y, width, height)
err = proc.Crop(0, 0, 400, 400)

// Putar gambar 90, 180, atau 270 derajat
err = proc.Rotate(90)
```

---

Lanjut ke [Caching](/id/guide/caching) untuk menyimpan hasil query dan komputasi di memori atau disk.
