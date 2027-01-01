package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

type SessionToken struct {
	SessionID string
	IssuedAt  int64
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
