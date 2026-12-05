package doc

import (
	"bufio"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

func TestGoLeanAssumedPackageName(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DOC_ASSUMED_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 2 || !strings.HasPrefix(fields[0], "x") || !strings.HasPrefix(fields[1], "x") {
			t.Fatalf("malformed fixture row %q", scanner.Text())
		}
		input, err := hex.DecodeString(fields[0][1:])
		if err != nil {
			t.Fatal(err)
		}
		want, err := hex.DecodeString(fields[1][1:])
		if err != nil {
			t.Fatal(err)
		}
		if got := assumedPackageName(string(input)); got != string(want) {
			t.Fatalf("assumedPackageName(%q) = %q, want %q", input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
