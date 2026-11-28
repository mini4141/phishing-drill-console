// Package tracking signs tracking tokens and serves the click, open and submit endpoints.
package tracking

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

// Token kinds.
const (
	KindClick  = "click"
	KindOpen   = "open"
	KindSubmit = "submit"
)

// Claims identify who a tracking link or pixel was issued to.
type Claims struct {
	Campaign  string `json:"campaign"`
	Recipient string `json:"recipient"`
	Kind      string `json:"kind"`
}

var enc = base64.RawURLEncoding

func mac(secret []byte, payload string) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(payload))
	return enc.EncodeToString(h.Sum(nil))
}

// Sign returns "<payload>.<hmac>", safe to put in a URL path.
func Sign(secret []byte, c Claims) string {
	b, _ := json.Marshal(c)
	p := enc.EncodeToString(b)
	return p + "." + mac(secret, p)
}

// Verify checks the signature and returns the claims.
func Verify(secret []byte, token string) (Claims, error) {
	var c Claims
	p, sig, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(mac(secret, p))) {
		return c, errors.New("invalid token")
	}
	b, err := enc.DecodeString(p)
	if err != nil {
		return c, errors.New("invalid token")
	}
	return c, json.Unmarshal(b, &c)
}
