package core

import (
	"crypto/rand"
	"encoding/hex"
)

// GenerateSecret liefert 64 Hex-Zeichen, wie "openssl rand -hex 32" in scripts/init-env.sh.
func GenerateSecret() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand nicht verfuegbar: " + err.Error())
	}
	return hex.EncodeToString(b)
}
