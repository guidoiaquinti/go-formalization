package gob

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanOverflowMessage(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_GOB_OVERFLOW_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	decimal := func(s string) string {
		fields := make([]string, len(s))
		for i := range len(s) {
			fields[i] = strconv.Itoa(int(s[i]))
		}
		return strings.Join(fields, " ")
	}
	checkName := func(name string) {
		t.Helper()
		got := overflow(name)
		want := fmt.Sprintf("value for \"%s\" out of range", name)
		if got == nil || got.Error() != want {
			t.Fatalf("overflow(%q) = %v, want %q", name, got, want)
		}
		if _, err := fmt.Fprintf(rows, "0 %s|%s\n", decimal(name), decimal(got.Error())); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"", "Field", "x\"y", "x\\y", "前", "\r\n\x00", "\xff\xc0\x80"} {
		checkName(name)
	}
	for b := range 256 {
		checkName(string([]byte{byte(b)}))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			name := make([]byte, random.IntN(33))
			for i := range name {
				name[i] = byte(random.Uint64())
			}
			checkName(string(name))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
