// Package ids makes the account ids: UUIDv7s, which sort by time.
package ids

import (
	"crypto/rand"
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
