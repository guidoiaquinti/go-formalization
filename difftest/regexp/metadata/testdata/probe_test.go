package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func metadataObserve(f func() string) (output string) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(runtime.Error); !ok || !strings.Contains(fmt.Sprint(p), "invalid memory address") {
				panic(p)
			}
			output = "panic"
		}
	}()
	return f()
}

func metadataFlag(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestGoLeanRegexpMetadata(t *testing.T) {
	compiled := MustCompile(`(?P<x>a|aa)(?P<x>b?)`)
	copy := compiled.Copy()
	copy.Longest()
	if compiled.FindString("aa") != "a" || copy.FindString("aa") != "aa" ||
		compiled.SubexpIndex("x") != 1 || compiled.NumSubexp() != 2 {
		t.Fatal("compiled regexp did not preserve copy and metadata behavior")
	}
	if pre, complete := MustCompile("ab[xy]").LiteralPrefix(); pre != "ab" || complete {
		t.Fatal("expected a partial literal prefix")
	}
	dir := os.Getenv("GOLEAN_REGEXP_METADATA_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"", "x", "y", "42", "a_b", "absent"}
	prefixes := []string{"", "ab", "é", "a\x00b"}
	prog := MustCompile("abc").prog
	renderNames := func(xs []string) string {
		if xs == nil {
			return "nil"
		}
		ids := make([]string, len(xs))
		for i, x := range xs {
			for j, name := range names {
				if x == name {
					ids[i] = strconv.Itoa(j)
				}
			}
		}
		return fmt.Sprintf("%d:[%s]", cap(xs), strings.Join(ids, ","))
	}
	prefixID := func(pre string) int {
		for i, p := range prefixes {
			if p == pre {
				return i
			}
		}
		return -1
	}
	render := func(re *Regexp) string {
		return fmt.Sprintf("%d %s %d %d %d", re.numSubexp, renderNames(re.subexpNames), prefixID(re.prefix),
			metadataFlag(re.prefixComplete), metadataFlag(re.longest))
	}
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
		var re *Regexp
		if number(0) == 0 {
			re = &Regexp{expr: "fixture", prog: prog, maxBitStateLen: 50, numSubexp: number(1),
				prefix: prefixes[number(3)], prefixComplete: number(4) == 1, prefixBytes: []byte(prefixes[number(3)]), longest: number(5) == 1}
			if capacity := number(2); capacity >= 0 {
				re.subexpNames = make([]string, len(fields)-7, capacity)
				for i := range re.subexpNames {
					re.subexpNames[i] = names[number(i+7)]
				}
			}
		}
		copied := metadataObserve(func() string {
			other := re.Copy()
			if other == re || !reflect.DeepEqual(re, other) || other.prog != re.prog ||
				cap(re.subexpNames) > 0 && &other.subexpNames[:cap(other.subexpNames)][0] != &re.subexpNames[:cap(re.subexpNames)][0] ||
				len(re.prefixBytes) > 0 && &other.prefixBytes[0] != &re.prefixBytes[0] {
				t.Fatalf("row %d: Copy did not return a fresh shallow copy", i)
			}
			return render(other)
		})
		longest := metadataObserve(func() string {
			if re == nil {
				re.Longest()
				return "nil receiver did not panic"
			}
			value := *re
			value.Longest()
			want := *re
			want.longest = true
			if !reflect.DeepEqual(value, want) {
				t.Fatalf("row %d: Longest changed other fields", i)
			}
			return render(&value)
		})
		count := metadataObserve(func() string { return strconv.Itoa(re.NumSubexp()) })
		captures := metadataObserve(func() string {
			got := re.SubexpNames()
			if cap(got) > 0 && &got[:cap(got)][0] != &re.subexpNames[:cap(re.subexpNames)][0] {
				t.Fatalf("row %d: SubexpNames did not borrow names", i)
			}
			return renderNames(got)
		})
		index := metadataObserve(func() string { return strconv.Itoa(re.SubexpIndex(names[number(6)])) })
		if number(6) == 0 && index != "-1" {
			t.Fatalf("row %d: empty name returned %s", i, index)
		}
		prefix := metadataObserve(func() string {
			pre, complete := re.LiteralPrefix()
			return fmt.Sprintf("%d %d", prefixID(pre), metadataFlag(complete))
		})
		fmt.Fprintln(&output, strings.Join([]string{copied, longest, count, captures, index, prefix}, " | "))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
