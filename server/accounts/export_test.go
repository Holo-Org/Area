package accounts

import (
	"encoding/base64"
	"fmt"

	"golang.org/x/crypto/argon2"
)

// OldHash returns the PHC string of password at m=8192, t=1: what a server with
// weaker parameters would have stored.
func OldHash(password string) string {
	salt := []byte("0123456789abcdef")
	tag := argon2.IDKey([]byte(password), salt, 1, 8192, 1, 32)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=19$m=8192,t=1,p=1$%s$%s", b64.EncodeToString(salt), b64.EncodeToString(tag))
}
