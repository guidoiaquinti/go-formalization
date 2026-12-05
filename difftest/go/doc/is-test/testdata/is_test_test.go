package doc

import (
	"bufio"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanDocIsTest(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DOC_IS_TEST_CASES"))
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
		var values [2]string
		for i, field := range fields[:2] {
			raw, ok := strings.CutPrefix(field, "x")
			if !ok {
				t.Fatalf("malformed byte field %q", field)
			}
			bytes, err := hex.DecodeString(raw)
			if err != nil {
				t.Fatal(err)
			}
			values[i] = string(bytes)
		}
		want, err := strconv.ParseBool(fields[2])
		if err != nil {
			t.Fatal(err)
		}
		if got := isTest(values[0], values[1]); got != want {
			t.Fatalf("isTest(%q, %q) = %t, want %t", values[0], values[1], got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
