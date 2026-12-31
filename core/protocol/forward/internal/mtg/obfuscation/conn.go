// Adapted from mtg-multi. See internal/mtg/LICENSE and NOTICE.md.
package obfuscation

import (
	"crypto/cipher"

	"github.com/Sownix21/xS-UI/core/protocol/forward/internal/mtg/essentials"
)

type conn struct {
	essentials.Conn

	sendCipher cipher.Stream
	recvCipher cipher.Stream
}

func (c conn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if n == 0 {
		return n, err
	}

	c.recvCipher.XORKeyStream(p, p[:n])

	return n, err
}

func (c conn) Write(p []byte) (int, error) {
	buf := make([]byte, len(p))
	c.sendCipher.XORKeyStream(buf, p)
	return c.Conn.Write(buf)
}
