package socktest

import (
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"testing"
)

func goLeanCookieFields(word uint64) [3]int {
	var octets [8]byte
	binary.BigEndian.PutUint64(octets[:], word)
	return [3]int{int(binary.BigEndian.Uint16(octets[:2])), int(binary.BigEndian.Uint32(octets[2:6])), int(octets[7])}
}

func TestGoLeanCookieFields(t *testing.T) {
	var rows strings.Builder
	observe := func(word uint64) {
		c := Cookie(word)
		actual := [3]int{c.Family(), c.Type(), c.Protocol()}
		if expected := goLeanCookieFields(word); actual != expected {
			t.Fatalf("cookie %#016x: Go returned %v, want %v", word, actual, expected)
		}
		fmt.Fprintf(&rows, "%d|%d %d %d\n", word, actual[0], uint32(actual[1]), actual[2])
	}
	observe(0)
	observe(^uint64(0))
	for i := range 64 {
		bit := uint64(1) << i
		observe(bit)
		observe(^bit)
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			observe(random.Uint64())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_SOCKTEST_COOKIE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestGoLeanCookieControls(t *testing.T) {
	for _, test := range []struct {
		name   string
		word   uint64
		field  int
		real   func(Cookie) int
		mutate func(uint64) int
	}{
		{"shift family one bit too far", 1 << 48, 0, Cookie.Family, func(w uint64) int { return int(w >> 49) }},
		{"truncate the type to 16 bits", 1 << 47, 1, Cookie.Type, func(w uint64) int { return int(uint16(w >> 16)) }},
		{"retain the neighboring protocol bit", 1 << 8, 2, Cookie.Protocol, func(w uint64) int { return int(w & 0x1ff) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			want := goLeanCookieFields(test.word)[test.field]
			if actual := test.real(Cookie(test.word)); actual != want {
				t.Fatalf("Go returned %d, want %d", actual, want)
			}
			if mutant := test.mutate(test.word); mutant == want {
				t.Fatalf("mutant returned the expected value %d", want)
			}
		})
	}
}
