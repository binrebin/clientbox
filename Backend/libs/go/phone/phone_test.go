package phone

import (
	"bytes"
	"testing"
)

func TestNormalize(t *testing.T) {
	const want = "+919876543210"
	for _, in := range []string{"9876543210", "09876543210", "919876543210", "+91 98765-43210", "00919876543210", " (98765) 43210 "} {
		if got, err := Normalize(in); err != nil || got != want {
			t.Errorf("Normalize(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "anonymous", "12345", "+91123", "98765432101234567", "0000000000", "98765x3210"} {
		if got, err := Normalize(in); err == nil {
			t.Errorf("Normalize(%q) = %q; want error", in, got)
		}
	}
}

func TestHash(t *testing.T) {
	key := bytes.Repeat([]byte("k"), 32)
	a, err := Hash(key, "9876543210")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Hash(key, "+91 98765 43210")
	if a != b || len(a) != 64 {
		t.Fatalf("same number must hash the same: %s %s", a, b)
	}
	if c, _ := Hash(bytes.Repeat([]byte("z"), 32), "9876543210"); c == a {
		t.Fatal("different keys must give different hashes")
	}
	if _, err := Hash([]byte("short"), "9876543210"); err != ErrShortKey {
		t.Fatalf("got %v", err)
	}
}
