package constant

import (
	"encoding/json"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type displayFixture struct {
	A, B, C, Prefix []byte
	Want            string
}

func TestGoLeanConstantDisplay(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSTANT_DISPLAY_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for row := 0; ; row++ {
		var data displayFixture
		if err := dec.Decode(&data); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned display rows", row)
				return
			}
			t.Fatal(err)
		}
		a, b, c, p := string(data.A), string(data.B), string(data.C), string(data.Prefix)
		back := []string{a, b, c, "sentinel"}
		window := back[:3]
		rev := reverse(window)
		if &rev[0] != &window[0] || cap(rev) != cap(window) || back[3] != "sentinel" || reverse(nil) != nil {
			t.Fatal("reverse changed slice geometry or sentinel")
		}
		pair := []string{a, b}
		if result := reverse(pair); !slices.Equal(result, []string{b, a}) {
			t.Fatal("reverse did not exchange a pair")
		}
		left := &stringVal{l: &stringVal{s: a}, r: &stringVal{s: b}}
		left.mu.Lock()
		pairPieces := left.appendReverse([]string{p})
		left.mu.Unlock()
		if !slices.Equal(pairPieces, []string{p, b, a}) {
			t.Fatal("appendReverse did not keep the supplied prefix and reverse leaves")
		}
		tree := &stringVal{l: left, r: &stringVal{s: c}}
		pre := make([]string, 1, 5)
		pre[0] = p
		tree.mu.Lock()
		pieces := tree.appendReverse(pre)
		tree.mu.Unlock()
		if &pre[0] != &pieces[0] || tree.l != left || tree.r == nil || left.l == nil || left.r == nil {
			t.Fatal("appendReverse changed tree or replaced reusable backing")
		}
		s := tree.String()
		if tree.l != nil || tree.r != nil || tree.s != a+b+c {
			t.Fatal("String failed to flatten its receiver")
		}
		exactTree := &stringVal{l: &stringVal{s: a + b}, r: &stringVal{s: c}}
		exact := exactTree.ExactString()
		if exactTree.l != nil || exactTree.r != nil || exactTree.s != a+b+c {
			t.Fatal("ExactString failed to flatten its receiver")
		}
		cv := complexVal{&stringVal{s: a}, &stringVal{s: b + c}}
		got := strings.Join([]string{nativePieces(rev), nativePieces(pieces), nativeRunes(s), nativeRunes(exact), nativeRunes(cv.String()), nativeRunes(cv.ExactString())}, "|")
		if got != data.Want {
			t.Fatalf("row %d: got %q want %q", row, got, data.Want)
		}
		empty := back[:0]
		if value := reverse(empty); value == nil || cap(value) != cap(empty) || !slices.Equal(rev, []string{c, b, a}) {
			t.Fatal("reverse mishandled empty or did not update original backing")
		}
	}
}

func nativePieces(s []string) string {
	out := make([]string, len(s))
	for i, v := range s {
		raw := make([]string, len(v))
		for j := range raw {
			raw[j] = strconv.Itoa(int(v[j]))
		}
		out[i] = strings.Join(raw, ",")
	}
	return strings.Join(out, ";")
}

func nativeRunes(s string) string {
	runes := []rune(s)
	out := make([]string, len(runes))
	for i, r := range runes {
		out[i] = strconv.Itoa(int(r))
	}
	return strings.Join(out, ",")
}
