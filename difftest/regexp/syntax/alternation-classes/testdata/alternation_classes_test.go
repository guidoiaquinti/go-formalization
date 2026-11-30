package syntax

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unsafe"
)

type fixtureClass struct {
	Op, Flags int
	Runes     []rune
}
type classAlternationFixture struct {
	Cleanable, Left, Right, Bottom fixtureClass
	Capacity, Count, Bar, Free     int
	Want                           string
}

func (n fixtureClass) regexp() *Regexp {
	return &Regexp{Op: Op(n.Op), Flags: Flags(n.Flags), Rune: slices.Clone(n.Runes)}
}

func formatAltClass(re *Regexp) string {
	values := make([]string, 0, len(re.Rune))
	for _, r := range re.Rune {
		values = append(values, strconv.FormatInt(int64(r), 10))
	}
	return fmt.Sprintf("%d,%d/%s", re.Op, re.Flags, strings.Join(values, ","))
}

func classIncludes(re *Regexp, r rune) bool {
	switch re.Op {
	case OpAnyChar:
		return true
	case OpAnyCharNotNL:
		return r != '\n'
	case OpLiteral:
		if r == re.Rune[0] {
			return true
		}
		if re.Flags&FoldCase == 0 {
			return false
		}
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			if next == re.Rune[0] {
				return true
			}
		}
	case OpCharClass:
		for i := 0; i < len(re.Rune); i += 2 {
			if re.Rune[i] <= r && r <= re.Rune[i+1] {
				return true
			}
		}
	}
	return false
}

func altClassTrace(t *testing.T, c classAlternationFixture) string {
	t.Helper()
	clean := c.Cleanable.regexp()
	old := make([]rune, len(clean.Rune), c.Capacity)
	copy(old, clean.Rune)
	clean.Rune = old
	cleanAlt(clean)
	origin := 0
	switch {
	case clean.Rune == nil:
		origin = 1
	case unsafe.SliceData(clean.Rune) == &clean.Rune0[0]:
		origin = 2
	case unsafe.SliceData(clean.Rune) != unsafe.SliceData(old):
		origin = 3
	}
	left, right := c.Left.regexp(), c.Right.regexp()
	if right.Op == OpEmptyMatch {
		right = c.Left.regexp()
	}
	first, second := left, right
	if first.Op < second.Op {
		first, second = second, first
	}
	before := &Regexp{Op: first.Op, Flags: first.Flags, Rune: slices.Clone(first.Rune)}
	mergeCharClass(first, second)
	for _, r := range []rune{0, 9, 10, 11, 'K', 'k', 's', 'S', 'K', 'ſ', 127, 128, unicode.MaxRune} {
		if got, want := classIncludes(first, r), classIncludes(before, r) || classIncludes(second, r); got != want {
			t.Fatalf("class merge at U+%04X got %t, want %t", r, got, want)
		}
	}

	bottom := c.Bottom.regexp()
	left, right = c.Left.regexp(), c.Right.regexp()
	bar := &Regexp{Op: Op(c.Bar)}
	prior := &Regexp{}
	ids := map[*Regexp]int{bottom: 1, left: 2, bar: 3, right: 4, prior: 5}
	nodes := []*Regexp{bottom, left, bar, right}
	p := parser{stack: nodes[4-c.Count:], height: map[*Regexp]int{left: 1, right: 1}}
	if c.Free != 0 {
		p.free = prior
	}
	oldFree := p.free
	changed := p.swapVerticalBar()
	freed := 0
	if p.free != oldFree {
		freed = ids[p.free]
		if freed != 2 && freed != 4 || p.free.Sub0[0] != oldFree {
			t.Fatal("unexpected freelist update")
		}
		if _, ok := p.height[p.free]; ok {
			t.Fatal("recycled class retained cached height")
		}
	}
	var stack []string
	for _, n := range p.stack {
		stack = append(stack, fmt.Sprintf("%d=%s", ids[n], formatAltClass(n)))
	}
	return fmt.Sprintf("%s:%d|%s|%t,%d,%d;%s", formatAltClass(clean), origin, formatAltClass(first),
		changed, ids[p.free], freed, strings.Join(stack, ":"))
}

func TestGoLeanAlternationClasses(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_REGEXP_ALTERNATION_CLASSES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c classAlternationFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d alternation class observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := altClassTrace(t, c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
