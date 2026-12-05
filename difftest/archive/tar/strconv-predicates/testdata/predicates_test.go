package tar

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanStrconvPredicates(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_STRCONV_INPUT"))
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
		integer := func(text string, width int) int64 {
			n, err := strconv.ParseInt(text, 10, width)
			if err != nil {
				t.Fatal(err)
			}
			return n
		}
		n, x := int(integer(fields[1], strconv.IntSize)), integer(fields[2], 64)
		buf := make([]byte, len(fields)-3)
		for i, token := range fields[3:] {
			buf[i] = byte(integer(token, 16))
		}
		raw := string(buf)
		filtered := toASCII(raw)
		codes := make([]string, len(filtered))
		for i, b := range []byte(filtered) {
			codes[i] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%t | %t | %t | [%s]", fitsInBase256(n, x), fitsInOctal(n, x),
			hasNUL(raw), strings.Join(codes, ","))

		if got != want {
			t.Fatalf("profile %d %s: Go=%q, want %q", profiles, row, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
