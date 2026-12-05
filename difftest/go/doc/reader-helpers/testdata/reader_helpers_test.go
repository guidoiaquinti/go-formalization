package doc

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanReaderHelpers(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DOC_READER_HELPER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		wire, want, ok := strings.Cut(scanner.Text(), "\t")
		fields := strings.Fields(wire)
		if !ok || len(fields) != 3 || !strings.HasPrefix(fields[2], "x") {
			t.Fatalf("malformed fixture row %q", scanner.Text())
		}
		flag, err := strconv.Atoi(fields[1])
		if err != nil {
			t.Fatal(err)
		}
		raw, err := hex.DecodeString(fields[2][1:])
		if err != nil {
			t.Fatal(err)
		}
		name := string(raw)
		var got string
		switch fields[0] {
		case "0":
			cleaned := clean(name)
			var output strings.Builder
			output.WriteString("bytes")
			for i := range len(cleaned) {
				fmt.Fprintf(&output, " %d", cleaned[i])
			}
			got = output.String()
		case "1":
			var r reader
			switch flag {
			case 1:
				r.types = map[string]*namedType{name: {}}
			case 2:
				r.types = map[string]*namedType{name: nil}
			case 3:
				r.types = map[string]*namedType{name + "_": {}}
			}
			got = strconv.FormatBool(r.isPredeclared(name))
		case "2":
			r := reader{mode: Mode(flag)}
			got = strconv.FormatBool(r.isVisible(name))
		default:
			t.Fatalf("unknown helper row %q", scanner.Text())
		}
		if got != want {
			t.Fatalf("%s: Go returned %q, want %q", scanner.Text(), got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
