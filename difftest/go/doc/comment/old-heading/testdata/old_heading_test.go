package comment

import (
	"bufio"
	"encoding/hex"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func checkOldHeadingRecognition(t *testing.T, line string, all []string, off int) (out string) {
	t.Helper()
	defer func() {
		if problem := recover(); problem != nil {
			if _, ok := problem.(runtime.Error); !ok {
				t.Fatalf("unexpected panic %T: %v", problem, problem)
			}
			out = "panic"
		}
	}()
	return strconv.FormatBool(isOldHeading(line, all, off))
}

func TestGoLeanOldHeading(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DOC_OLD_HEADING_CASES"))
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
	parser := &parseDoc{
		Parser: &Parser{Words: map[string]string{"Heading": "https://example.invalid"}},
		Doc:    &Doc{Links: []*LinkDef{{Text: "Heading", URL: "https://example.invalid"}}},
		lookupSym: func(_, _ string) bool {
			panic("oldHeading should not consult symbol lookup")
		},
	}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			t.Fatalf("malformed fixture row %q", scanner.Text())
		}
		off, err := strconv.Atoi(fields[0])
		if err != nil {
			t.Fatal(err)
		}
		line, wantText, wantResult := unhex(fields[1]), unhex(fields[2]), fields[3]
		var all []string
		for _, raw := range fields[4:] {
			all = append(all, unhex(raw))
		}
		if result := checkOldHeadingRecognition(t, line, all, off); result != wantResult {
			t.Fatalf("isOldHeading(%q, %q, %d) = %s, want %s", line, all, off, result, wantResult)
		}
		for _, d := range []*parseDoc{parser, nil} {
			block, ok := d.oldHeading(line).(*Heading)
			if !ok || block == nil || len(block.Text) != 1 {
				t.Fatalf("oldHeading(%q), nil receiver %t: unexpected block %#v", line, d == nil, block)
			}
			got, plain := block.Text[0].(Plain)
			if !plain || string(got) != wantText {
				t.Fatalf("oldHeading(%q), nil receiver %t: got %#v, want Plain %q", line, d == nil, block.Text[0], wantText)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
