package tar

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFormatFlags(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_FLAGS_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	profiles := 0
	for scanner.Scan() {
		profiles++
		row, want, ok := strings.Cut(scanner.Text(), "\t")
		if !ok {
			t.Fatalf("profile %d has no expected result", profiles)
		}
		fields := strings.Fields(row)
		integer := func(text string) uint {
			n, err := strconv.ParseUint(text, 10, strconv.IntSize)
			if err != nil {
				t.Fatal(err)
			}
			return uint(n)
		}
		f, m := Format(integer(fields[1])), Format(integer(fields[2]))
		buf := make([]byte, len(fields)-3)
		for i, token := range fields[3:] {
			buf[i] = byte(integer(token))
		}
		union, intersection, difference := f, f, f
		union.mayBe(m)
		intersection.mayOnlyBe(m)
		difference.mustNotBe(m)
		got := fmt.Sprintf("%s | %t | %d %d %d | %t", f.String(), f.has(m), uint(union),
			uint(intersection), uint(difference), isASCII(string(buf)))
		if got != want {
			t.Fatalf("profile %d %s: Go=%q, want %q", profiles, row, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if profiles != 116274 {
		t.Fatalf("read %d profiles, want 116274", profiles)
	}
}
