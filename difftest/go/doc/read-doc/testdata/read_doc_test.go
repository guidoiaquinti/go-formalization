package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func readDocPanicked(action func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	action()
	return false
}

func TestGoLeanReadDoc(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_READ_DOC_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(old string, group *ast.CommentGroup, present bool) {
		t.Helper()
		var node *reader
		stored := &Note{UID: "sentinel"}
		receiver, textOK := 0, 1
		if present {
			receiver = 1
			node = &reader{doc: old, mode: PreserveAST, notes: map[string][]*Note{"BUG": {stored}}}
		}

		var text string
		if readDocPanicked(func() { text = group.Text() }) {
			textOK = 0
		}
		panicked := readDocPanicked(func() { node.readDoc(group) })
		if panicked != (textOK == 0 || !present) {
			t.Fatalf("present=%t CommentGroup.Text success=%d: unexpected panic state %t", present, textOK, panicked)
		}
		observation := "panic"
		if present {
			bucket := node.notes["BUG"]
			if node.mode != PreserveAST || len(node.notes) != 1 || len(bucket) != 1 || bucket[0] != stored || stored.UID != "sentinel" {
				t.Fatal("readDoc changed unrelated reader state")
			}
			if panicked {
				if node.doc != old {
					t.Fatalf("readDoc overwrote %q before panic: %q", old, node.doc)
				}
			} else {
				want := text
				if old != "" {
					want = strings.Join([]string{old, text}, "\n")
				}
				if got := node.doc; got != want {
					t.Fatalf("readDoc from %q and %q = %q, want %q", old, text, got, want)
				}
				raw := make([]string, len(want))
				for i := range len(want) {
					raw[i] = strconv.Itoa(int(want[i]))
				}
				observation = "doc:" + strings.Join(raw, ",")
			}
		}
		fmt.Fprintf(out, "%d %d %d", receiver, textOK, len(old))
		for _, raw := range []string{old, text} {
			for i := range len(raw) {
				fmt.Fprintf(out, " %d", raw[i])
			}
		}
		fmt.Fprintf(out, "~%s\n", observation)
	}
	comments := func(texts ...string) *ast.CommentGroup {
		list := make([]*ast.Comment, len(texts))
		for i, text := range texts {
			list[i] = &ast.Comment{Slash: token.Pos(3 + i*53), Text: text}
		}
		return &ast.CommentGroup{List: list}
	}
	emit("", nil, false)
	emit("", nil, true)
	emit("old\n", nil, true)
	emit("", comments(), true)
	emit("\xffold\x00", comments("// \xffnew\x00"), true)
	emit("", comments("// \xffnew\x00"), true)
	emit("old", comments("//   "), true)
	emit("old", comments("//go:directive"), true)
	emit("old\n", comments("/* line\n * second */", "// tail"), true)
	emit("", comments("// p", "//", "// q"), true)
	emit("old", &ast.CommentGroup{List: []*ast.Comment{nil}}, true)
	emit("old", comments("/"), true)
	emit("", comments("// valid"), false)
	emit("", comments(""), false)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		raw := func() string {
			data := make([]byte, rng.IntN(21))
			for i := range data {
				data[i] = byte(rng.Uint32())
			}
			return string(data)
		}
		for range 17_000 {
			old := raw()
			if rng.IntN(4) == 0 {
				old = ""
			}
			var group *ast.CommentGroup
			switch rng.IntN(7) {
			case 0:
				group = comments("// "+raw(), "// "+raw(), "//")
			case 1:
				group = comments("/* " + raw() + "\n " + raw() + " */")
			case 2:
				group = comments("// "+raw(), "//go:directive")
			case 3:
				group = comments()
			case 4:
				group = comments("//")
			case 5:
				group = comments("// " + raw())
				if rng.IntN(5) == 0 {
					group.List = append(group.List, nil)
				}
			}
			emit(old, group, rng.IntN(13) != 0)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
