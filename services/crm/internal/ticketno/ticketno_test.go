package ticketno

import (
	"strings"
	"testing"
)

func TestNewIsEasyToSay(t *testing.T) {
	var used [10]bool
	for i := range 20000 {
		length := MinLength + i%3
		n, err := New(length)
		if err != nil || len(n) != length || n[0] == '0' || strings.Trim(n, "0123456789") != "" {
			t.Fatal(n, err)
		}
		for j := 1; j < len(n); j++ {
			if n[j] == n[j-1] {
				t.Fatalf("repeated digit in %s", n)
			}
		}
		used[n[1]-'0'] = true
	}
	for d, ok := range used {
		if !ok {
			t.Errorf("digit %d never appears", d)
		}
	}
}
