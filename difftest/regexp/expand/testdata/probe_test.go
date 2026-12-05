package regexp

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func expansionBytes(data []byte) string {
	xs := make([]string, len(data))
	for i, b := range data {
		xs[i] = strconv.Itoa(int(b))
	}
	return "[" + strings.Join(xs, ",") + "]"
}

func TestGoLeanRegexpExpand(t *testing.T) {
	// Duplicate names resolve to the first participating capture.
	compiled := MustCompile(`(?P<n>A)?(?P<n>B)(?P<x>C)?`)
	if got := compiled.ExpandString(nil, "$n-${x}-$$", "B", compiled.FindStringSubmatchIndex("B")); string(got) != "B--$" {
		t.Fatalf("compiled expansion: got %q, want B--$", got)
	}
	dir := os.Getenv("GOLEAN_REGEXP_EXPAND_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	source := []byte{65, 66, 67, 68, 0, 255, 0xc3, 0xa9}
	alternate := []byte{0xa9, 0xc3, 255, 0, 68, 67, 66, 65}
	prefix := []byte{240, 241}
	re := &Regexp{subexpNames: []string{"", "n", "n", "x", "01"}}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		fields := strings.Fields(row)
		number := func(n int) int {
			x, err := strconv.Atoi(fields[n])
			if err != nil {
				t.Fatalf("row %d: %v", i, err)
			}
			return x
		}
		match := make([]int, number(0))
		for i := range match {
			match[i] = number(i + 2)
		}
		template := make([]byte, number(1))
		for i := range template {
			template[i] = byte(number(i + 2 + len(match)))
		}
		name, index, rest, valid := extract(string(template))
		flag := 0
		if valid {
			flag = 1
		}
		if len(template) == 0 && (name != "" || index != 0 || rest != "" || valid) {
			t.Fatalf("row %d: extract returned fields for an empty input", i)
		}
		publicBytes := re.Expand(bytes.Clone(prefix), template, source, match)
		publicString := re.ExpandString(bytes.Clone(prefix), string(template), string(source), match)
		private := re.expand(bytes.Clone(prefix), string(template), source, string(alternate), match)
		if !bytes.Equal(publicBytes, publicString) || !bytes.Equal(private, publicBytes) {
			t.Fatalf("row %d: equivalent expansion paths diverged", i)
		}
		if len(template) == 0 && !bytes.Equal(publicBytes, prefix) {
			t.Fatalf("row %d: expansion did not preserve the prefix", i)
		}
		fmt.Fprintf(&output, "%s %d %s %d | %s | %s | %s\n", expansionBytes([]byte(name)), index,
			expansionBytes([]byte(rest)), flag, expansionBytes(publicBytes), expansionBytes(publicString), expansionBytes(private))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
