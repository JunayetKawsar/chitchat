package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGenerateAndVerifyToken(t *testing.T) {
	secret := "test-secret-key-12345"
	sessionID := "sess_abc123"

	token := GenerateToken(sessionID, secret)
	if token == "" {
		t.Fatalf("expected non-empty token")
	}

	sess, err := VerifyToken(token, secret, 3600)
	if err != nil {
		t.Fatalf("failed to verify valid token: %v", err)
	}

	if sess.SessionID != sessionID {
		t.Errorf("expected session ID %s, got %s", sessionID, sess.SessionID)
	}
}

func TestVerifyToken_Expired(t *testing.T) {
	secret := "test-secret-key-12345"
	oldTime := time.Now().Add(-2 * time.Hour).Unix()
	payload := "sess_old:" + strconv.FormatInt(oldTime, 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	token := payload + "." + hex.EncodeToString(mac.Sum(nil))

	_, err := VerifyToken(token, secret, 3600)
	if err == nil {
		t.Errorf("expected error for expired token, got nil")
	}
}

func TestVerifyToken_BadSignature(t *testing.T) {
	secret := "test-secret-key-12345"
	token := GenerateToken("sess_bad", secret)

	_, err := VerifyToken(token, "wrong-secret", 3600)
	if err == nil {
		t.Errorf("expected error for wrong secret, got nil")
	}
}

var sigKey = []byte("test-signing-key-32-bytes-padding!")

func TestNewSessionHandler_SetsCookie(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/session", nil)
	w := httptest.NewRecorder()
	NewSessionHandler(sigKey).ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want 200", w.Code)
	}
	cookie := w.Header().Get("Set-Cookie")
	if !strings.Contains(cookie, "HttpOnly") {
		t.Error("cookie missing HttpOnly")
	}
	if !strings.Contains(cookie, "SameSite=Lax") {
		t.Error("cookie missing SameSite=Lax")
	}
}

func TestSessionFromCookie_ValidRoundtrip(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/session", nil)
	w := httptest.NewRecorder()
	NewSessionHandler(sigKey).ServeHTTP(w, req)

	cookieLine := w.Header().Get("Set-Cookie")
	parts := strings.SplitN(cookieLine, "=", 2)
	if len(parts) < 2 {
		t.Fatal("cannot parse Set-Cookie header")
	}
	val := strings.SplitN(parts[1], ";", 2)[0]

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/cards", nil)
	req2.AddCookie(&http.Cookie{Name: cookieName, Value: val})
	sid, err := SessionFromCookie(req2, sigKey)
	if err != nil {
		t.Fatalf("SessionFromCookie: %v", err)
	}
	if sid == "" {
		t.Error("empty session id")
	}
}

func TestSessionFromCookie_TamperedValue(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: "tampered.value"})
	_, err := SessionFromCookie(req, sigKey)
	if err == nil {
		t.Fatal("expected error for tampered cookie, got nil")
	}
}

func TestSessionCookieSize(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/session", nil)
	w := httptest.NewRecorder()
	NewSessionHandler(sigKey).ServeHTTP(w, req)
	cookieLine := w.Header().Get("Set-Cookie")
	parts := strings.SplitN(cookieLine, "=", 2)
	if len(parts) < 2 {
		t.Fatal("cannot parse Set-Cookie header")
	}
	val := strings.SplitN(parts[1], ";", 2)[0]
	if len(val) > 200 {
		t.Errorf("cookie value too large: %d bytes (max 200)", len(val))
	}
}
