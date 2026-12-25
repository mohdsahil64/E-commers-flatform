// Package auth implements authentication (password hashing, JWT issue/verify,
// portal-scoped login/register) and authorization (RBAC middleware).
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"runtime"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

// Passwords are hashed with Argon2id (OWASP's first choice): it needs a lot of
// memory per guess, which makes GPU / ASIC cracking of a leaked database far
// more expensive than bcrypt. Settings follow OWASP's minimum recommendation
// (19 MiB, 2 passes, 1 lane). Hashes are stored in the standard PHC string
// format, so the parameters travel with each hash and can be raised later.
//
// Old bcrypt hashes keep working: CheckPassword accepts both, and a user's hash
// is upgraded to Argon2id automatically the next time they sign in
// (NeedsRehash + Service.upgradeHash).
const (
	argonMemoryKiB = 19 * 1024
	argonTime      = 2
	argonThreads   = 1
	argonKeyLen    = 32
	argonSaltLen   = 16
	argonPrefix    = "$argon2id$"
)

// argonSem caps how many hashes run at once. Each one allocates ~19 MiB, so an
// unbounded burst of logins could exhaust the server's memory.
var argonSem = make(chan struct{}, max(2, runtime.NumCPU()))

// HashPassword returns an Argon2id hash of the plaintext password. The cost
// argument is kept for source compatibility with the old bcrypt signature and
// is ignored.
func HashPassword(plain string, _ int) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	argonSem <- struct{}{}
	key := argon2.IDKey([]byte(plain), salt, argonTime, argonMemoryKiB, argonThreads, argonKeyLen)
	<-argonSem
	return fmt.Sprintf("%sv=%d$m=%d,t=%d,p=%d$%s$%s",
		argonPrefix, argon2.Version, argonMemoryKiB, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key)), nil
}

// CheckPassword reports whether plain matches the stored hash (Argon2id, or a
// legacy bcrypt hash).
func CheckPassword(hash, plain string) bool {
	if strings.HasPrefix(hash, argonPrefix) {
		return checkArgon(hash, plain)
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// NeedsRehash reports whether a stored hash should be replaced on the next
// successful sign-in (legacy bcrypt, or Argon2id with weaker parameters).
func NeedsRehash(hash string) bool {
	if !strings.HasPrefix(hash, argonPrefix) {
		return true
	}
	var version, m, t, p int
	parts := strings.Split(hash, "$")
	if len(parts) != 6 {
		return true
	}
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil {
		return true
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return true
	}
	return m < argonMemoryKiB || t < argonTime
}

func checkArgon(hash, plain string) bool {
	parts := strings.Split(hash, "$") // "", argon2id, v=19, m=..,t=..,p=.., salt, key
	if len(parts) != 6 {
		return false
	}
	var m, t uint32
	var p uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil {
		return false
	}
	// Guard against a tampered hash asking for absurd memory.
	if m == 0 || m > 256*1024 || t == 0 || t > 10 || p == 0 || p > 8 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false
	}
	argonSem <- struct{}{}
	got := argon2.IDKey([]byte(plain), salt, t, m, p, uint32(len(want)))
	<-argonSem
	return subtle.ConstantTimeCompare(got, want) == 1
}
