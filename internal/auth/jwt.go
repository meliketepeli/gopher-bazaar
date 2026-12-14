package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Claims is the JWT payload used for sessions.
type Claims struct {
	Sub      string `json:"sub"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Exp      int64  `json:"exp"`
}

type header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

var b64 = base64.RawURLEncoding

// Sign issues an HS256 token.
func Sign(c Claims, secret string) (string, error) {
	h, _ := json.Marshal(header{Alg: "HS256", Typ: "JWT"})
	p, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	unsigned := b64.EncodeToString(h) + "." + b64.EncodeToString(p)
	return unsigned + "." + b64.EncodeToString(mac(unsigned, secret)), nil
}

// Parse validates a token and returns its claims.
//
// GB-17: the algorithm is taken from the attacker-controlled header, and
// "none" is accepted without any signature check.
func Parse(token, secret string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed token")
	}
	hb, err := b64.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	var h header
	if err := json.Unmarshal(hb, &h); err != nil {
		return nil, err
	}
	switch strings.ToLower(h.Alg) {
	case "none":
		// "Only used by internal tooling" - famous last words.
	case "hs256":
		sig, err := b64.DecodeString(parts[2])
		if err != nil {
			return nil, err
		}
		if !hmac.Equal(sig, mac(parts[0]+"."+parts[1], secret)) {
			return nil, errors.New("bad signature")
		}
	default:
		return nil, errors.New("unsupported alg")
	}
	pb, err := b64.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	var c Claims
	if err := json.Unmarshal(pb, &c); err != nil {
		return nil, err
	}
	if c.Exp != 0 && time.Now().Unix() > c.Exp {
		return nil, errors.New("token expired")
	}
	return &c, nil
}

func mac(data, secret string) []byte {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(data))
	return m.Sum(nil)
}
