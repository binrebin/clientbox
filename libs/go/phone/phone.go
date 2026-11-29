// Package phone normalises Indian phone numbers and derives the caller hash
// used to give each number one review vote per shop.
package phone

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

// ErrInvalid means the input is not a usable phone number. Withheld or lost
// caller IDs end up here, and such calls must not produce a vote.
var ErrInvalid = errors.New("phone: invalid number")

// ErrShortKey means the HMAC key is too weak to protect caller hashes.
var ErrShortKey = errors.New("phone: hash key must be at least 32 bytes")

// Normalize returns the E.164 form. Numbers without "+" are read as Indian:
// 10 digits, optionally prefixed with 0, 91 or 0091.
func Normalize(raw string) (string, error) {
	s := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(raw))
	plus := strings.HasPrefix(s, "+")
	s = strings.TrimPrefix(s, "+")
	if s == "" || strings.Trim(s, "0123456789") != "" {
		return "", ErrInvalid
	}
	if !plus && strings.HasPrefix(s, "00") {
		s, plus = s[2:], true
	}
	if !plus {
		switch {
		case len(s) == 10 && s[0] != '0':
			s = "91" + s
		case len(s) == 11 && s[0] == '0' && s[1] != '0':
			s = "91" + s[1:]
		case len(s) == 12 && strings.HasPrefix(s, "91"):
		default:
			return "", ErrInvalid
		}
	}
	if len(s) < 8 || len(s) > 15 || s[0] == '0' {
		return "", ErrInvalid
	}
	if strings.HasPrefix(s, "91") && len(s) != 12 {
		return "", ErrInvalid
	}
	return "+" + s, nil
}

// Hash returns hex HMAC-SHA256(key, E.164(raw)).
func Hash(key []byte, raw string) (string, error) {
	if len(key) < 32 {
		return "", ErrShortKey
	}
	n, err := Normalize(raw)
	if err != nil {
		return "", err
	}
	m := hmac.New(sha256.New, key)
	m.Write([]byte(n))
	return hex.EncodeToString(m.Sum(nil)), nil
}
