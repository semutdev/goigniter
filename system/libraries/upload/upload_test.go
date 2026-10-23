package upload

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// fileHeader builds a multipart.FileHeader for a file with the given name and content.
func fileHeader(t *testing.T, name string, content []byte) *multipart.FileHeader {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("file", name)
	if err != nil {
		t.Fatal(err)
	}
	part.Write(content)
	w.Close()

	r := httptest.NewRequest("POST", "/", &body)
	r.Header.Set("Content-Type", w.FormDataContentType())
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		t.Fatal(err)
	}
	return r.MultipartForm.File["file"][0]
}

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestUploadRequiresAllowedTypes(t *testing.T) {
	u := New(Config{UploadPath: t.TempDir()})
	_, err := u.DoWithFile(fileHeader(t, "a.png", pngBytes(t, 1, 1)))
	if err != ErrNoAllowedTypes {
		t.Errorf("got %v, want ErrNoAllowedTypes", err)
	}
}

func TestUploadBlocksBrowserExecutableFiles(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)
	html := []byte(`<script>alert(1)</script>`)

	tests := []struct {
		name    string
		content []byte
	}{
		{"x.svg", svg},
		{"x.html", html},
		{"x.htm", html},
		{"x.js", []byte("alert(1)")},
		{"x.php.png", pngBytes(t, 1, 1)},
		{"x.php.", html},
	}

	for _, tt := range tests {
		// Even when the developer lists the extension, it must be refused.
		u := New(Config{UploadPath: t.TempDir(), AllowedTypes: "png|svg|html|htm|js"})
		if _, err := u.DoWithFile(fileHeader(t, tt.name, tt.content)); err != ErrSuspiciousFile {
			t.Errorf("%s: got %v, want ErrSuspiciousFile", tt.name, err)
		}
	}
}

func TestUploadRejectsUnlistedAndMismatchedTypes(t *testing.T) {
	dir := t.TempDir()
	u := New(Config{UploadPath: dir, AllowedTypes: "png|jpg"})

	if _, err := u.DoWithFile(fileHeader(t, "a.txt", []byte("hello"))); err != ErrInvalidType {
		t.Errorf("unlisted extension: got %v, want ErrInvalidType", err)
	}
	if _, err := u.DoWithFile(fileHeader(t, "noext", pngBytes(t, 1, 1))); err != ErrInvalidType {
		t.Errorf("missing extension: got %v, want ErrInvalidType", err)
	}
	if _, err := u.DoWithFile(fileHeader(t, "fake.png", []byte("<html>not an image</html>"))); err != ErrMimeMismatch {
		t.Errorf("fake png: got %v, want ErrMimeMismatch", err)
	}
}

func TestUploadRandomNamesAreUnique(t *testing.T) {
	dir := t.TempDir()
	content := pngBytes(t, 1, 1)
	seen := map[string]bool{}

	for i := 0; i < 50; i++ {
		u := New(Config{UploadPath: dir, AllowedTypes: "png", FileName: "random"})
		res, err := u.DoWithFile(fileHeader(t, "a.png", content))
		if err != nil {
			t.Fatalf("upload %d: %v", i, err)
		}
		if seen[res.FileName] {
			t.Fatalf("duplicate random file name %q", res.FileName)
		}
		seen[res.FileName] = true
	}
}

func TestUploadDoesNotOverwriteByDefault(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{UploadPath: dir, AllowedTypes: "png"}

	if _, err := New(cfg).DoWithFile(fileHeader(t, "a.png", pngBytes(t, 1, 1))); err != nil {
		t.Fatal(err)
	}
	if _, err := New(cfg).DoWithFile(fileHeader(t, "a.png", pngBytes(t, 2, 2))); err != ErrFileExists {
		t.Errorf("second upload: got %v, want ErrFileExists", err)
	}

	cfg.Overwrite = true
	if _, err := New(cfg).DoWithFile(fileHeader(t, "a.png", pngBytes(t, 2, 2))); err != nil {
		t.Errorf("overwrite upload failed: %v", err)
	}
}

func TestImageProcessorRejectsHugeDimensions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.png")
	if err := os.WriteFile(path, pngBytes(t, 300, 300), 0644); err != nil {
		t.Fatal(err)
	}

	ip := NewImageProcessor(ImageConfig{Source: path, Width: 10, Height: 10, MaxPixels: 300*300 - 1})
	if err := ip.Resize(); err != ErrImageTooLarge {
		t.Errorf("got %v, want ErrImageTooLarge", err)
	}

	ip = NewImageProcessor(ImageConfig{Source: path, Width: 10, Height: 10})
	if err := ip.Resize(); err != nil {
		t.Errorf("resize within default limit failed: %v", err)
	}
}
