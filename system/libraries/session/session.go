package session

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/semutdev/goigniter/system/core"
)

// Config holds session configuration.
type Config struct {
	Secret      string        // HMAC signing key (required, min 32 bytes recommended)
	CookieName  string        // Cookie name (default: "goigniter_session")
	MaxAge      int           // Session max age in seconds (default: 86400)
	Path        string        // Cookie path (default: "/")
	Domain      string        // Cookie domain
	HttpOnly    bool          // HTTP only flag (default: true)
	Secure      bool          // Secure flag (default: false, set true in production)
	SameSite    http.SameSite // SameSite policy (default: Lax)
	Encrypt     bool          // Enable encryption (default: false, requires 32-byte key)
	EncryptKey  []byte        // Encryption key (32 bytes for AES-256)
}

// Session represents a user session.
type Session struct {
	ID        string            `json:"id"`
	Data      map[string]any    `json:"data"`
	Flash     map[string]string `json:"flash"`
	ExpiresAt int64             `json:"expires_at"`
}

var (
	config     Config
	configOnce sync.Once
)

// MinSecretLength is the minimum accepted length of Config.Secret in bytes.
const MinSecretLength = 32

// Init initializes the session with the given configuration.
// It panics if Secret is shorter than MinSecretLength, because a weak or
// empty secret lets anyone forge session cookies.
func Init(cfg Config) {
	if len(cfg.Secret) < MinSecretLength {
		panic("session: Secret must be at least 32 bytes (generate one with session.MustGenerateKeyHex(32))")
	}
	configOnce.Do(func() {
		config = cfg
		if config.CookieName == "" {
			config.CookieName = "goigniter_session"
		}
		if config.MaxAge == 0 {
			config.MaxAge = 86400 // 24 hours
		}
		if config.Path == "" {
			config.Path = "/"
		}
		if config.SameSite == 0 {
			config.SameSite = http.SameSiteLaxMode
		}
		config.HttpOnly = true // Always true for security

		// Validate encryption key if encryption is enabled
		if config.Encrypt {
			if len(config.EncryptKey) != 32 {
				panic("session: EncryptKey must be 32 bytes for AES-256 encryption")
			}
		}
	})
}

// Get retrieves or creates a session for the current request.
func Get(c *core.Context) *Session {
	// Try to load from cookie
	cookie, err := c.Cookie(config.CookieName)
	if err == nil && cookie.Value != "" {
		session, err := decode(cookie.Value)
		if err == nil && session.ExpiresAt > time.Now().Unix() {
			return session
		}
	}

	// Create new session
	return &Session{
		ID:        generateID(),
		Data:      make(map[string]any),
		Flash:     make(map[string]string),
		ExpiresAt: time.Now().Unix() + int64(config.MaxAge),
	}
}

// Save saves the session to a cookie.
func (s *Session) Save(c *core.Context) error {
	if len(config.Secret) < MinSecretLength {
		return ErrNotInitialized
	}

	// Update expiry
	s.ExpiresAt = time.Now().Unix() + int64(config.MaxAge)

	// Encode session
	value, err := encode(s)
	if err != nil {
		return err
	}

	// Set cookie
	cookie := &http.Cookie{
		Name:     config.CookieName,
		Value:    value,
		Path:     config.Path,
		Domain:   config.Domain,
		MaxAge:   config.MaxAge,
		HttpOnly: config.HttpOnly,
		Secure:   config.Secure,
		SameSite: config.SameSite,
	}
	c.SetCookie(cookie)

	return nil
}

// Set stores a value in the session.
func (s *Session) Set(key string, value any) {
	if s.Data == nil {
		s.Data = make(map[string]any)
	}
	s.Data[key] = value
}

// Get retrieves a value from the session.
func (s *Session) Get(key string) any {
	if s.Data == nil {
		return nil
	}
	return s.Data[key]
}

// GetString retrieves a string value from the session.
func (s *Session) GetString(key string) string {
	if v, ok := s.Data[key].(string); ok {
		return v
	}
	return ""
}

// GetInt retrieves an int value from the session.
func (s *Session) GetInt(key string) int {
	switch v := s.Data[key].(type) {
	case int:
		return v
	case float64:
		return int(v)
	default:
		return 0
	}
}

// Delete removes a value from the session.
func (s *Session) Delete(key string) {
	delete(s.Data, key)
}

// Clear removes all data from the session.
func (s *Session) Clear() {
	s.Data = make(map[string]any)
	s.Flash = make(map[string]string)
}

// Destroy destroys the session by clearing the cookie.
func (s *Session) Destroy(c *core.Context) {
	cookie := &http.Cookie{
		Name:     config.CookieName,
		Value:    "",
		Path:     config.Path,
		Domain:   config.Domain,
		MaxAge:   -1,
		HttpOnly: config.HttpOnly,
		Secure:   config.Secure,
		SameSite: config.SameSite,
	}
	c.SetCookie(cookie)
}

// --- Flash Messages ---

// SetFlash sets a flash message.
func SetFlash(c *core.Context, key, value string) {
	session := Get(c)
	if session.Flash == nil {
		session.Flash = make(map[string]string)
	}
	session.Flash[key] = value
	session.Save(c)
}

// GetFlash retrieves and removes a flash message.
func GetFlash(c *core.Context, key string) string {
	session := Get(c)
	if session.Flash == nil {
		return ""
	}

	value, exists := session.Flash[key]
	if !exists {
		return ""
	}

	// Remove flash after reading
	delete(session.Flash, key)
	session.Save(c)

	return value
}

// HasFlash checks if a flash message exists.
func HasFlash(c *core.Context, key string) bool {
	session := Get(c)
	if session.Flash == nil {
		return false
	}
	_, exists := session.Flash[key]
	return exists
}

// --- Internal Functions ---

// encode encodes and signs a session (optionally encrypts if enabled).
func encode(s *Session) (string, error) {
	// JSON encode
	data, err := json.Marshal(s)
	if err != nil {
		return "", err
	}

	var payload []byte
	if config.Encrypt && len(config.EncryptKey) == 32 {
		// Encrypt
		payload, err = encrypt(data, config.EncryptKey)
		if err != nil {
			return "", err
		}
	} else {
		// Base64 encode only
		payload = []byte(base64.URLEncoding.EncodeToString(data))
	}

	// Sign with HMAC
	encoded := string(payload)
	signature := sign(encoded)

	// Return encoded.signature
	return encoded + "." + signature, nil
}

// decode decodes and verifies a session.
func decode(value string) (*Session, error) {
	// Split value into encoded and signature
	parts := splitOnce(value, ".")
	if len(parts) != 2 {
		return nil, ErrInvalidSession
	}

	encoded, signature := parts[0], parts[1]

	// Verify signature
	if !verify(encoded, signature) {
		return nil, ErrInvalidSignature
	}

	var data []byte
	var err error

	if config.Encrypt && len(config.EncryptKey) == 32 {
		// Decrypt
		data, err = decrypt([]byte(encoded), config.EncryptKey)
		if err != nil {
			return nil, ErrInvalidSession
		}
	} else {
		// Base64 decode
		data, err = base64.URLEncoding.DecodeString(encoded)
		if err != nil {
			return nil, err
		}
	}

	// JSON decode
	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, err
	}

	return &session, nil
}

// sign creates an HMAC signature.
func sign(data string) string {
	h := hmac.New(sha256.New, []byte(config.Secret))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

// verify checks an HMAC signature.
// It always fails when the session has not been initialized with a secret.
func verify(data, signature string) bool {
	if len(config.Secret) < MinSecretLength {
		return false
	}
	expected := sign(data)
	return hmac.Equal([]byte(expected), []byte(signature))
}

// encrypt encrypts data using AES-GCM.
func encrypt(plaintext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return []byte(base64.URLEncoding.EncodeToString(ciphertext)), nil
}

// decrypt decrypts data using AES-GCM.
func decrypt(ciphertext, key []byte) ([]byte, error) {
	data, err := base64.URLEncoding.DecodeString(string(ciphertext))
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, ErrInvalidSession
	}

	nonce, cipherData := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, cipherData, nil)
	if err != nil {
		return nil, ErrInvalidSession
	}

	return plaintext, nil
}

// generateID generates a random session ID.
func generateID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("session: failed to generate session ID: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// splitOnce splits a string on the first occurrence of sep.
func splitOnce(s, sep string) []string {
	for i := 0; i < len(s); i++ {
		if s[i] == sep[0] {
			return []string{s[:i], s[i+1:]}
		}
	}
	return []string{s}
}

// Errors
var (
	ErrInvalidSession   = &SessionError{"invalid session"}
	ErrInvalidSignature = &SessionError{"invalid signature"}
	ErrNotInitialized   = &SessionError{"session not initialized, call session.Init() first"}
)

type SessionError struct {
	Message string
}

func (e *SessionError) Error() string {
	return e.Message
}
