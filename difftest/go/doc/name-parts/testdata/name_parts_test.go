package doc

import (
	"bufio"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

func TestGoLeanDocNameParts(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DOC_NAME_PARTS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 3 {
			t.Fatalf("malformed fixture row %q", scanner.Text())
		}
		var values [3]string
		for i, field := range fields {
			raw, ok := strings.CutPrefix(field, "x")
			if !ok {
				t.Fatalf("malformed fixture field %q", field)
			}
			bytes, err := hex.DecodeString(raw)
			if err != nil {
				t.Fatal(err)
			}
			values[i] = string(bytes)
		}
		name := values[0]
		if got := removeStar(name); got != values[1] {
			t.Fatalf("removeStar(%q) = %q, want %q", name, got, values[1])
		}
		if got := nameWithoutInst(name); got != values[2] {
			t.Fatalf("nameWithoutInst(%q) = %q, want %q", name, got, values[2])
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
