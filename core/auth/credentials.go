package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strings"
)

const passwordHashVersion = "v1"

func HashPassword(plain string) (string, error) {
	if plain == "" {
		return "", fmt.Errorf("mật khẩu không được rỗng")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("sinh salt mật khẩu: %w", err)
	}
	return fmt.Sprintf("%s$%s$%s", passwordHashVersion, hex.EncodeToString(salt), hex.EncodeToString(saltedSHA256(salt, plain))), nil
}

func VerifyPassword(plain, encodedHash string) bool {
	if plain == "" || encodedHash == "" {
		return false
	}
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 3 || parts[0] != passwordHashVersion {
		return false
	}
	salt, err := hex.DecodeString(parts[1])
	if err != nil || len(salt) == 0 {
		return false
	}
	expected, err := hex.DecodeString(parts[2])
	if err != nil || len(expected) != sha256.Size {
		return false
	}
	return subtle.ConstantTimeCompare(saltedSHA256(salt, plain), expected) == 1
}

func saltedSHA256(salt []byte, plain string) []byte {
	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(":"))
	h.Write([]byte(plain))
	return h.Sum(nil)
}
