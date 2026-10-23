package session

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/semutdev/goigniter/system/core"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func init() {
	Init(Config{Secret: testSecret})
}

// forgeCookie builds a session cookie signed with the given key.
func forgeCookie(key string) string {
	payload := base64.URLEncoding.EncodeToString([]byte(
		`{"id":"x","data":{"user_id":1,"user_role":"admin"},"flash":{},"expires_at":9999999999}`))
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(payload))
	return payload + "." + hex.EncodeToString(h.Sum(nil))
}

// readRole runs a request carrying cookie and returns the session's user_role.
func readRole(cookie string) any {
	app := core.New()
	var role any
	app.GET("/", func(c *core.Context) error {
		role = Get(c).Get("user_role")
		return nil
	})
	r := httptest.NewRequest("GET", "/", nil)
	r.AddCookie(&http.Cookie{Name: "goigniter_session", Value: cookie})
	app.ServeHTTP(httptest.NewRecorder(), r)
	return role
}

func TestInitRejectsShortSecret(t *testing.T) {
	for _, secret := range []string{"", "short", strings.Repeat("a", MinSecretLength-1)} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Init with %d-byte secret should panic", len(secret))
				}
			}()
			Init(Config{Secret: secret})
		}()
	}
}

func TestForgedCookieRejected(t *testing.T) {
	if role := readRole(forgeCookie("")); role != nil {
		t.Errorf("cookie signed with empty key accepted, role = %v", role)
	}
	if role := readRole(forgeCookie("wrong-secret-wrong-secret-wrong-secret")); role != nil {
		t.Errorf("cookie signed with wrong key accepted, role = %v", role)
	}
	if role := readRole(forgeCookie(testSecret)); role != "admin" {
		t.Errorf("validly signed cookie rejected, role = %v", role)
	}
}

func TestUninitializedSessionRejectsEverything(t *testing.T) {
	saved := config
	config = Config{CookieName: "goigniter_session"}
	defer func() { config = saved }()

	if role := readRole(forgeCookie("")); role != nil {
		t.Errorf("uninitialized session accepted forged cookie, role = %v", role)
	}

	app := core.New()
	var saveErr error
	app.GET("/", func(c *core.Context) error {
		saveErr = Get(c).Save(c)
		return nil
	})
	app.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if saveErr != ErrNotInitialized {
		t.Errorf("Save on uninitialized session: got %v, want ErrNotInitialized", saveErr)
	}
}
