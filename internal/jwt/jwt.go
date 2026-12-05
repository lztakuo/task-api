package jwt

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

func Sign(userID int, secret string, ttl time.Duration) (string, error) {
	h := header{Alg: "HS256", Typ: "JWT"}
	c := claims{Sub: userID, Exp: time.Now().Add(ttl).Unix()}

	headerJSON, err := json.Marshal(h)
	if err != nil {
		return "", err
	}
	claimsJSON, err := json.Marshal(c)
	if err != nil {
		return "", err
	}

	headerEncoded := base64.RawURLEncoding.EncodeToString([]byte(headerJSON))
	claimsEncoded := base64.RawURLEncoding.EncodeToString([]byte(claimsJSON))
	signingInput := headerEncoded + "." + claimsEncoded

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	signature := base64.RawURLEncoding.EncodeToString([]byte(mac.Sum(nil)))
	return signingInput + "." + signature, nil
}

func Verify(token string, secret string) (int, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return 0, errors.New("invalid token")
	}
	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	signature := base64.RawURLEncoding.EncodeToString([]byte(mac.Sum(nil)))
	if ok := hmac.Equal([]byte(parts[2]), []byte(signature)); !ok {
		return 0, errors.New("invalid token")
	}

	var c claims
	claimsDecoded, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return 0, err
	}
	if err := json.Unmarshal(claimsDecoded, &c); err != nil {
		return 0, err
	}
	if c.Exp < time.Now().Unix() {
		return 0, errors.New("token expired")
	}
	return c.Sub, nil
}
