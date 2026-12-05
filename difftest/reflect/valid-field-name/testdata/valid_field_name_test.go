package reflect_test

import (
	"bufio"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanValidFieldName(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REFLECT_VALID_FIELD_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	line := 0
	for scan.Scan() {
		line++
		raw, result, ok := strings.Cut(scan.Text(), "|")
		if !ok {
			t.Fatalf("line %d has no expected result", line)
		}
		parts := strings.Fields(raw)
		if len(parts) == 0 || parts[0] != "1" {
			t.Fatalf("invalid input row %d", line)
		}
		name := make([]byte, len(parts)-1)
		for i, word := range parts[1:] {
			b, err := strconv.ParseUint(word, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			name[i] = byte(b)
		}
		want, err := strconv.ParseBool(result)
		if err != nil {
			t.Fatal(err)
		}
		if got := reflect.GoLeanIsValidFieldName(string(name)); got != want {
			t.Fatalf("line %d: name %q: reflect returned %t, independent oracle returned %t", line, name, got, want)
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
}
