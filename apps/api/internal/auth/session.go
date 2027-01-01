package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const cookieName = "vk_sess"

type SessionToken struct {
	SessionID string
	IssuedAt  int64
}

type sessionPayload struct {
	ID       string `json:"i"`
	IssuedAt int64  `json:"t"`
}

func GenerateToken(sessionID string, secret string) string {
	issuedAt := time.Now().Unix()
	payload := sessionID + ":" + strconv.FormatInt(issuedAt, 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	sig := hex.EncodeToString(mac.Sum(nil))
	return payload + "." + sig
}

func VerifyToken(token string, secret string, maxAgeSeconds int64) (*SessionToken, error) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return nil, errors.New("invalid token format")
	}

	payload, sigHex := parts[0], parts[1]
	sig, err := hex.DecodeString(sigHex)
	if err != nil {
		return nil, errors.New("invalid signature encoding")
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	if !hmac.Equal(mac.Sum(nil), sig) {
		return nil, errors.New("signature mismatch")
	}

	subParts := strings.SplitN(payload, ":", 2)
	if len(subParts) != 2 {
		return nil, errors.New("invalid payload format")
	}

	sessionID := subParts[0]
	issuedAt, err := strconv.ParseInt(subParts[1], 10, 64)
	if err != nil {
		return nil, errors.New("invalid timestamp format")
	}

	if maxAgeSeconds > 0 {
		age := time.Now().Unix() - issuedAt
		if age < 0 || age > maxAgeSeconds {
			return nil, errors.New("token expired")
		}
	}

	return &SessionToken{
		SessionID: sessionID,
		IssuedAt:  issuedAt,
	}, nil
}

// NewSessionHandler creates an opaque, HMAC-signed anonymous session cookie.
func NewSessionHandler(signingKey []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sid := make([]byte, 16)
		if _, err := rand.Read(sid); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		payload := sessionPayload{
			ID:       base64.RawURLEncoding.EncodeToString(sid),
			IssuedAt: time.Now().Unix(),
		}
		raw, _ := json.Marshal(payload)
		sig := sign(raw, signingKey)
		value := base64.RawURLEncoding.EncodeToString(raw) + "." + base64.RawURLEncoding.EncodeToString(sig)

		http.SetCookie(w, &http.Cookie{
			Name:     cookieName,
			Value:    value,
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
			Path:     "/",
			MaxAge:   86400 * 30,
		})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"sessionId": payload.ID})
	}
}

// SessionFromCookie validates the signed session cookie and returns the session ID.
func SessionFromCookie(r *http.Request, signingKey []byte) (string, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return "", errors.New("no session cookie")
	}
	parts := strings.SplitN(c.Value, ".", 2)
	if len(parts) != 2 {
		return "", errors.New("malformed cookie")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", fmt.Errorf("decode payload: %w", err)
	}
	gotSig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", fmt.Errorf("decode sig: %w", err)
	}
	expected := sign(raw, signingKey)
	if !hmac.Equal(gotSig, expected) {
		return "", errors.New("invalid signature")
	}
	var p sessionPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return "", fmt.Errorf("parse payload: %w", err)
	}
	return p.ID, nil
}

func sign(data []byte, key []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}
