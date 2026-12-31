---
title: Upload Library
description: Secure file uploads with MIME sniffing and pure-Go image processing in Goigniter.
sidebar:
  order: 10
---

The `system/libraries/upload` package handles multipart file uploads with content-based MIME validation, executable extension blocklists, path-traversal protection, and pure-Go image manipulation (`CatmullRom` scaling).

## Uploading a File

Configure `upload.New(upload.Config{...})` and call `uploader.Do(fieldName, c.Request)`:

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
		AllowedTypes: "jpg|jpeg|png|gif", // required!
		MaxSize:      2048,               // max size in KB (2 MB)
		FileName:     "random",           // "random", "timestamp", "original", or custom string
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

:::caution[Security Guarantees]
Files uploaded under `public/` are served from your app's origin. Goigniter therefore:
- Requires an explicit `AllowedTypes` list (`ErrNoAllowedTypes` if empty).
- Always blocks browser-executable formats (`html`, `svg`, `js`, `php`, etc.) even if listed in `AllowedTypes` to prevent stored XSS.
- Verifies that the file's magic bytes match its extension (`ErrMimeMismatch`) and rejects double extensions or null-byte/path-traversal tricks.
- Recommends `FileName: "random"` so uploaded filenames cannot be guessed or collide.
:::

## Image Processing (`ImageProcessor`)

Resize, fit, center-fill, crop, rotate, or generate thumbnails in pure Go (no ImageMagick or CGO required; protected against decompression bombs via `MaxPixels`):

```go
proc := upload.NewImageProcessor(upload.ImageConfig{
	Source:              res.FilePath,
	Destination:         res.FilePath, // empty or same path overwrites source
	Width:               1200,
	Height:              800,
	Quality:             85,
	MaintainAspectRatio: true,
	CreateThumbnail:     true,
	ThumbnailPrefix:     "thumb_",
	ThumbnailWidth:      200,
	ThumbnailHeight:     200,
})

// High-quality resize (+ generates thumb_<filename> when CreateThumbnail is true)
if err := proc.Resize(); err != nil {
	return err
}
```

Other operations on `*upload.ImageProcessor`:

```go
// Resize & center-crop to fill exact Width x Height
err := proc.Fill()

// Crop an explicit region (x, y, width, height)
err = proc.Crop(0, 0, 400, 400)

// Rotate by 90, 180, or 270 degrees
err = proc.Rotate(90)
```

---

Next: [Caching](/en/guide/caching) for storing expensive query results in memory or on disk.
