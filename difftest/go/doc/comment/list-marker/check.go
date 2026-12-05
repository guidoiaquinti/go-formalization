package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var markerPattern = regexp.MustCompile(`(?s)^(?:[-*+•]|([0-9]+)[.)])([ \t].*)$`)

func reference(line string) (num, rest string, ok bool) {
	match := markerPattern.FindStringSubmatch(strings.TrimFunc(line, unicode.IsSpace))
	if match == nil || strings.TrimFunc(match[2], unicode.IsSpace) == "" {
		return "", "", false
	}
	return match[1], match[2], true
}

func leanBytes(data string) string {
	var out strings.Builder
	out.WriteByte('x')
	for i := range len(data) {
		out.WriteByte(',')
		out.WriteString(strconv.Itoa(int(data[i])))
	}
	return out.String()
}

func cases() ([]string, int) {
	lines := []string{"", "\x00", "\xff", "\xe2\x80", strings.Repeat("9", 512) + ". long",
		"\u00a0\u2003\u3000", "1. \xff\x00\u00a0", "x 12. not first", "\u200b* body"}
	markers := []string{"*", "+", "-", "•", "1.", "007)", "0", "1:", "٢.", "１２)", "––", "\xe2\x80"}
	whitespace := []string{"", " ", "\t", " \t", "\n", "\r", "\u00a0", "\u2003", "\t\u00a0"}
	bodies := []string{"", "a", "\t\u3000", "\n\xff", "α β", "\x00・"}
	for _, marker := range markers {
		for _, space := range whitespace {
			for _, body := range bodies {
				for _, surrounds := range []string{"", "\u0085\u00a0"} {
					lines = append(lines, surrounds+marker+space+body+surrounds)
				}
			}
		}
	}
	boundaries := len(lines)
	seeds := []int64{17, 2718, 65537}
	for sample, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		pick := func(values []string) string { return values[rng.Intn(len(values))] }
		randomBytes := func(max int) string {
			data := make([]byte, rng.Intn(max+1))
			rng.Read(data)
			return string(data)
		}
		for range 50000*(sample+1)/len(seeds) - 50000*sample/len(seeds) {
			var line string
			switch rng.Intn(4) {
			case 0:
				line = randomBytes(32)
			case 1:
				line = pick(whitespace) + pick(markers) + pick(whitespace) + randomBytes(24) + pick(whitespace)
			case 2:
				num := make([]byte, rng.Intn(48)+1)
				for i := range num {
					num[i] = '0' + byte(rng.Intn(10))
				}
				line = pick(whitespace) + string(num) + pick([]string{".", ")", ":", ""}) + pick(whitespace) + randomBytes(24)
			case 3:
				line = pick(whitespace) + pick(markers) + pick(whitespace) + pick(bodies) + pick(whitespace)
			}
			lines = append(lines, line)
		}
	}
	return lines, boundaries
}

func compare() error {
	lines, boundaries := cases()
	var native, lean strings.Builder
	wants := make([]string, len(lines))
	for i, line := range lines {
		num, rest, ok := reference(line)
		fmt.Fprintf(&native, "x%x x%x x%x %t\n", line, num, rest, ok)
		fmt.Fprintln(&lean, leanBytes(line))
		wants[i] = fmt.Sprintf("%s %s %t %t", leanBytes(num), leanBytes(rest), ok, ok)
	}
	temp, err := os.MkdirTemp("", "golean-doc-list-marker-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "cases")
	if err := os.WriteFile(path, []byte(native.String()), 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_LIST_MARKER_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanListMarker",
		"difftest/go/doc/comment/list-marker/testdata/list_marker_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-list-marker", len(lines), strings.NewReader(lean.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d %q: Lean got %q, want %q", i, lines[i], got, wants[i])
		}
	}
	fmt.Printf("go/doc/comment listMarker and isList agreed on %d boundaries and %d samples (seeds [17 2718 65537])\n",
		boundaries, len(lines)-boundaries)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
