// Package ticketno makes ticket numbers that are easy to say and hear digit by
// digit: no leading zero and no digit twice in a row.
package ticketno

import (
	"crypto/rand"
	"math/big"
)

// MinLength is the usual length; callers lengthen it when numbers get crowded.
const MinLength = 4

// New returns a random number of the given length.
func New(length int) (string, error) {
	out := make([]byte, length)
	for i := range out {
		// The first digit is 1..9. Later ones are any of the 9 other than the last.
		n, err := rand.Int(rand.Reader, big.NewInt(9))
		if err != nil {
			return "", err
		}
		d := byte(n.Int64())
		if i == 0 {
			d++
		} else if d >= out[i-1]-'0' {
			d++
		}
		out[i] = '0' + d
	}
	return string(out), nil
}
