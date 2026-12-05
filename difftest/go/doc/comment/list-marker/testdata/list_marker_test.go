package comment

import (
	"bufio"
	"encoding/hex"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanListMarker(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DOC_LIST_MARKER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	unhex := func(field string) string {
		t.Helper()
		value, err := hex.DecodeString(strings.TrimPrefix(field, "x"))
		if err != nil {
			t.Fatal(err)
		}
		return string(value)
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 4 {
			t.Fatalf("malformed fixture row %q", scanner.Text())
		}
		line, wantNum, wantRest := unhex(fields[0]), unhex(fields[1]), unhex(fields[2])
		wantOK, err := strconv.ParseBool(fields[3])
		if err != nil {
			t.Fatal(err)
		}
		num, rest, ok := listMarker(line)
		if num != wantNum || rest != wantRest || ok != wantOK {
			t.Fatalf("listMarker(%q) = (%q, %q, %t), want (%q, %q, %t)", line, num, rest, ok, wantNum, wantRest, wantOK)
		}
		if got := isList(line); got != wantOK {
			t.Fatalf("isList(%q) = %t, want %t", line, got, wantOK)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
