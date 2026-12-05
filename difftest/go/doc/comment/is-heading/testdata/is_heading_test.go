package comment

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanIsHeading(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DOC_COMMENT_IS_HEADING_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 || (fields[0] != "0" && fields[0] != "1") {
			t.Fatalf("invalid input row %q", scanner.Text())
		}
		raw := make([]byte, len(fields)-1)
		for i, field := range fields[1:] {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			raw[i] = byte(b)
		}
		if got, want := isHeading(string(raw)), fields[0] == "1"; got != want {
			t.Fatalf("isHeading(%q) = %t, want %t", raw, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
