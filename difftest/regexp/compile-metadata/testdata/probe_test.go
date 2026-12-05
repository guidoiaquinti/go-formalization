package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp/syntax"
	"strconv"
	"strings"
	"testing"
)

func compileMetadataWords(data []byte) string {
	xs := make([]string, len(data))
	for i, b := range data {
		xs[i] = strconv.Itoa(int(b))
	}
	return "[" + strings.Join(xs, ",") + "]"
}

func compileMetadataFlag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func renderCompileMetadata(r *Regexp) string {
	names := make([]string, len(r.subexpNames))
	for i, name := range r.subexpNames {
		names[i] = compileMetadataWords([]byte(name))
	}
	return fmt.Sprintf("%s %d %d %d %d %d %s %d %d %d %d %s %d %d %d %d %d",
		compileMetadataWords([]byte(r.expr)), len(r.prog.Inst), r.prog.Start, r.prog.NumCap,
		compileMetadataFlag(r.onepass != nil), r.numSubexp, strings.Join(names, ","), r.cond,
		compileMetadataFlag(r.longest), r.matchcap, r.minInputLen, compileMetadataWords([]byte(r.prefix)),
		compileMetadataFlag(r.prefixComplete), r.prefixEnd, r.prefixRune, r.maxBitStateLen, r.mpool)
}

func captureCompileMetadata(f func() *Regexp) (result string) {
	defer func() {
		if p := recover(); p != nil {
			s, ok := p.(string)
			if !ok {
				panic(p)
			}
			result = compileMetadataWords([]byte(s))
		}
	}()
	return renderCompileMetadata(f())
}

func TestGoLeanRegexpCompileMetadata(t *testing.T) {
	if MustCompile("a|ab").FindString("ab") != "a" || MustCompilePOSIX("a|ab").FindString("ab") != "ab" {
		t.Fatal("ordinary or POSIX match policy changed")
	}
	dir := os.Getenv("GOLEAN_REGEXP_COMPILE_METADATA_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	result := func(r *Regexp, err error) string {
		if err != nil {
			return compileMetadataWords([]byte(err.Error()))
		}
		return renderCompileMetadata(r)
	}
	for i, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		fields := strings.Fields(row)
		number := func(n int) int {
			x, err := strconv.Atoi(fields[n])
			if err != nil {
				t.Fatalf("row %d: %v", i, err)
			}
			return x
		}
		raw := make([]byte, len(fields)-2)
		for j := range raw {
			raw[j] = byte(number(j + 2))
		}
		expr := string(raw)
		direct := result(compile(expr, syntax.Flags(number(0)), number(1) == 1))
		ordinary := result(Compile(expr))
		posix := result(CompilePOSIX(expr))
		must := captureCompileMetadata(func() *Regexp { return MustCompile(expr) })
		mustPOSIX := captureCompileMetadata(func() *Regexp { return MustCompilePOSIX(expr) })
		prior := MustCompile("old")
		old := renderCompileMetadata(prior)
		err := prior.UnmarshalText(raw)
		unmarshal := "nil"
		state := renderCompileMetadata(prior)
		if err != nil {
			unmarshal = compileMetadataWords([]byte(err.Error()))
			if old != state {
				t.Fatalf("row %d: rejected text changed receiver metadata", i)
			}
		}
		fmt.Fprintf(&output, "%s | %s | %s | %s | %s | %s %s\n", direct, ordinary, posix, must, mustPOSIX, unmarshal, state)
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
