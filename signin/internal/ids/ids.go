// Package ids makes the account ids: UUIDv7s, which sort by time, and
// the ids of imported accounts, which their subjects give.
package ids

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"sync"
	"time"
)

var (
	mu   sync.Mutex
	last [16]byte
)

// New returns a UUIDv7 that sorts after every one made before in this
// process, so ids made in a row keep their order.
func New() [16]byte {
	var u [16]byte
	ms := uint64(time.Now().UnixMilli())
	binary.BigEndian.PutUint64(u[:8], ms<<16)
	_, _ = rand.Read(u[6:])
	u[6] = 0x70 | u[6]&0x0f
	u[8] = 0x80 | u[8]&0x3f
	mu.Lock()
	defer mu.Unlock()
	if string(u[:]) <= string(last[:]) {
		u = last
		for i := 15; i >= 9; i-- {
			u[i]++
			if u[i] != 0 {
				break
			}
		}
	}
	last = u
	return u
}

// Hex is an id's 32 hex digits.
func Hex(id [16]byte) string { return hex.EncodeToString(id[:]) }

// OfSubject is the id of the account whose subject is s. A subject that is
// an id's lowercase hex is that id, so an account's own subject maps back
// to it. Any other subject, such as one an earlier issuer gave, maps to the
// first bytes of its hash, shaped as a version 8 UUID. The same subject is
// always the same id, which is how the store finds an account by the sub of
// a token and refuses a subject twice.
func OfSubject(s string) [16]byte {
	var id [16]byte
	if b, err := hex.DecodeString(s); err == nil && len(b) == len(id) && hex.EncodeToString(b) == s {
		copy(id[:], b)
		return id
	}
	h := sha256.Sum256([]byte("signin subject\x00" + s))
	copy(id[:], h[:])
	id[6] = 0x80 | id[6]&0x0f
	id[8] = 0x80 | id[8]&0x3f
	return id
}
