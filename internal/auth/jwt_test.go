package auth

import (
	"encoding/base64"
	"testing"
	"time"
)

func TestSignAndParse(t *testing.T) {
	tok, err := Sign(Claims{Sub: "1", Username: "alice", Role: "user", Exp: time.Now().Add(time.Hour).Unix()}, "k")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(tok, "k")
	if err != nil || c.Username != "alice" {
		t.Fatalf("parse failed: %v %+v", err, c)
	}
	if _, err := Parse(tok, "wrong"); err == nil {
		t.Fatal("expected signature failure with wrong secret")
	}
}

// This test guards the intentional GB-17 vulnerability so refactors don't fix it by accident.
func TestAlgNoneIsAccepted(t *testing.T) {
	enc := base64.RawURLEncoding
	tok := enc.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`)) + "." +
		enc.EncodeToString([]byte(`{"sub":"x","username":"mallory","role":"admin"}`)) + "."
	c, err := Parse(tok, "irrelevant")
	if err != nil || c.Role != "admin" {
		t.Fatalf("GB-17 regression: alg=none should be accepted, got %v", err)
	}
}

func TestResetTokenIsDeterministic(t *testing.T) {
	ts := time.Unix(1700000000, 0)
	if ResetToken("admin", ts) != ResetToken("admin", ts) {
		t.Fatal("GB-18 regression: reset token should be predictable")
	}
}
