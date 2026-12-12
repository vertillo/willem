package web

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	hashMemory      = 64 * 1024
	hashTime        = 3
	hashThreads     = 4
	maxPasswordSize = 1024
)

var passwordPrefix = fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$", argon2.Version, hashMemory, hashTime, hashThreads)

type passwordHash struct {
	salt, key []byte
}

func HashPassword(password string) (string, error) {
	if len(password) < 12 || len(password) > maxPasswordSize {
		return "", errors.New("password must be between 12 and 1024 bytes")
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	key := argon2.IDKey([]byte(password), salt, hashTime, hashMemory, hashThreads, 32)
	return passwordPrefix + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key), nil
}

func parsePasswordHash(encoded string) (passwordHash, error) {
	value, found := strings.CutPrefix(encoded, passwordPrefix)
	if found {
		salt, key, ok := strings.Cut(value, "$")
		if ok {
			saltBytes, saltErr := base64.RawStdEncoding.DecodeString(salt)
			keyBytes, keyErr := base64.RawStdEncoding.DecodeString(key)
			if saltErr == nil && keyErr == nil && len(saltBytes) == 16 && len(keyBytes) == 32 {
				return passwordHash{saltBytes, keyBytes}, nil
			}
		}
	}
	return passwordHash{}, errors.New("set WILLEM_PASSWORD, or WILLEM_PASSWORD_HASH using willem hash-password")
}

func (p passwordHash) matches(password string) bool {
	key := argon2.IDKey([]byte(password), p.salt, hashTime, hashMemory, hashThreads, 32)
	return subtle.ConstantTimeCompare(key, p.key) == 1
}
