// Package auth contains password hashing and a hand-rolled JWT implementation.
//
// Everything in this package is INSECURE ON PURPOSE. Do not copy it.
package auth

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"time"
)

// HashPassword hashes a password.
//
// GB-06: unsalted MD5 is fast to brute-force and identical passwords share a hash.
func HashPassword(pw string) string {
	sum := md5.Sum([]byte(pw))
	return hex.EncodeToString(sum[:])
}

// ResetToken builds a password reset token.
//
// GB-18: the token only depends on the username and the current Unix second,
// so anyone who knows (roughly) when a reset was requested can recompute it.
func ResetToken(username string, t time.Time) string {
	sum := md5.Sum([]byte(fmt.Sprintf("%s:%d", username, t.Unix())))
	return hex.EncodeToString(sum[:])
}
