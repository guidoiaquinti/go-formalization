package json

import (
	"bufio"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanNameFold(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_NAME_FOLD"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 61080
	if override := os.Getenv("GOLEAN_JSONV2_NAME_FOLD_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(bufio.NewReader(f))
	octets := func(b []byte) string {
		fields := make([]string, len(b))
		for i, v := range b {
			fields[i] = strconv.Itoa(int(v))
		}
		return strings.Join(fields, ",")
	}
	for i := 0; ; i++ {
		var r struct {
			Rune                      int32
			Casing                    int8
			Insensitive, Delimiter    bool
			Name, Field, Prefix, Want string
		}
		if err := dec.Decode(&r); err == io.EOF && i == count {
			t.Logf("%d pinned name fold rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var flags jsonflags.Flags
		if r.Insensitive {
			flags.Set(jsonflags.MatchCaseInsensitiveNames | 1)
		}
		if r.Delimiter {
			flags.Set(jsonflags.MatchCaseSensitiveDelimiter | 1)
		}
		f := structField{fieldOptions: fieldOptions{name: r.Field, casing: r.Casing}}
		match := 0
		if f.matchFoldedName([]byte(r.Name), &flags) {
			match = 1
		}
		got := fmt.Sprintf("%d|%s|%s|%d|%d", foldRune(rune(r.Rune)), octets(appendFoldedName([]byte(r.Prefix), []byte(r.Name))),
			octets(foldName([]byte(r.Name))), match, boolsCompare(r.Insensitive, r.Delimiter))
		if got != r.Want {
			t.Fatalf("row %d with byte input %q: Go %q, Lean %q", i, r.Name, got, r.Want)
		}
	}
}
