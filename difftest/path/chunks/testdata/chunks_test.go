package path_test

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPathChunks(t *testing.T) {
	var rows bytes.Buffer
	wire := func(s string) string {
		fields := make([]string, len(s))
		for i := range len(s) {
			fields[i] = strconv.Itoa(int(s[i]))
		}
		return strings.Join(fields, ",")
	}
	observe := func(pattern, name, golden string) {
		t.Helper()
		star, chunk, suffix := path.GoLeanScanChunk(pattern)
		r, tail, escErr := path.GoLeanGetEsc(pattern)
		rest, matched, chunkErr := path.GoLeanMatchChunk(pattern, name)
		for _, err := range []error{escErr, chunkErr} {
			if err != nil && err != path.ErrBadPattern {
				t.Fatalf("pattern %q, name %q: unexpected error %v", pattern, name, err)
			}
		}
		result := fmt.Sprintf("%t:%s:%s %d:%t:%s %t:%t:%s",
			star, wire(chunk), wire(suffix), r, escErr != nil, wire(tail), matched, chunkErr != nil, wire(rest))
		if golden != "" && result != golden {
			t.Fatalf("pattern %q, name %q: got %q, want %q", pattern, name, result, golden)
		}
		fmt.Fprint(&rows, len(pattern))
		for _, s := range []string{pattern, name} {
			for i := range len(s) {
				fmt.Fprintf(&rows, " %d", s[i])
			}
		}
		fmt.Fprintf(&rows, "|%s\n", result)
	}
	for _, c := range []struct{ pattern, name, golden string }{
		{"", "x", "false:: 0:true: true:false:120"},
		{"**", "**tail", "true:: 42:false:42 true:false:116,97,105,108"},
		{"\\*", "*x", "false:92,42: 42:true: true:false:120"},
		{"?", "/", "false:63: 63:true: false:false:"},
		{"a[", "b", "false:97,91: 97:false:91 false:true:"},
		{"a*b", "a*b", "false:97:42,98 97:false:42,98 true:false:"},
		{"[^a-c]", "dx", ""}, {"[/]", "/x", ""}, {"[z-a]", "zx", ""},
		{"\xffx", "\xffxyz", ""}, {"éx", "éx", ""}, {"[*]*", "**", ""},
	} {
		observe(c.pattern, c.name, c.golden)
	}
	for b := range 256 {
		raw := string([]byte{byte(b)})
		observe(raw, raw+"x", "")
		observe("["+raw+"]*", raw+"*x", "")
	}
	atoms := []string{"*", "\\*", "?", "[", "]", "[é-ê]", "[^b]", "\\", "[a-c]", "/", "a", "\xff", "\x00"}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var pattern string
			if i%2 == 0 {
				data := make([]byte, random.Intn(32))
				random.Read(data)
				pattern = string(data)
			} else {
				var scratch strings.Builder
				for range random.Intn(8) {
					scratch.WriteString(atoms[random.Intn(len(atoms))])
				}
				pattern = scratch.String()
			}
			name := pattern + "x"
			if i%3 == 0 {
				data := make([]byte, random.Intn(32))
				random.Read(data)
				name = string(data)
			}
			observe(pattern, name, "")
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_PATH_CHUNKS_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
