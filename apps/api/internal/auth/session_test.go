package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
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

	_, err := VerifyToken(token, secret, 3600) // max age 1 hour, token is 2 hours old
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
