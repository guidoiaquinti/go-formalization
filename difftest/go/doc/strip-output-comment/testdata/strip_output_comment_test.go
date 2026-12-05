package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanStripOutputComment(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_STRIP_OUTPUT_COMMENT_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	run := func(body *ast.BlockStmt, groups []*ast.CommentGroup, extra int) {
		if groups != nil {
			backing := make([]*ast.CommentGroup, len(groups), len(groups)+extra)
			copy(backing, groups)
			groups = backing
		}
		var left, right, stop token.Pos
		stmtID := 0
		var originalBody ast.BlockStmt
		if body != nil {
			originalBody = *body
			left, right, stop = body.Lbrace, body.Rbrace, body.End()
			if body.List != nil {
				stmtID = 1
			}
		}
		fmt.Fprintf(w, "%d %d %d %d %d %d %d %d", bit(body != nil), left, right, stop, stmtID,
			bit(groups != nil), cap(groups), len(groups))
		var selected int = -1
		var wantText string
		wantFailed := false
		active := body != nil
		ids := map[*ast.CommentGroup]int{}
		original := slices.Clone(groups[:cap(groups)])
		for i, group := range groups {
			var text string
			failed := func() (failed bool) {
				defer func() { failed = recover() != nil }()
				text = group.Text()
				return
			}()
			pos, end := group.Pos(), group.End()
			id, known := ids[group]
			if !known {
				id = i + 1
				ids[group] = id
			}
			fmt.Fprintf(w, " %d %d %d %d %d", id, pos, end, bit(!failed), len(text))
			for i := range len(text) {
				fmt.Fprintf(w, " %d", text[i])
			}
			if active && pos >= left {
				if end > stop {
					active = false
				} else {
					selected = i
					wantText = text
					wantFailed = failed
				}
			}
		}
		copied := false
		wantRight := right
		wantComments := groups
		wantCap := cap(groups)
		if selected >= 0 && !wantFailed {
			_, _, copied = leanExampleOutputPrefix(wantText)
			if copied {
				wantRight = groups[selected].Pos()
				wantComments = make([]*ast.CommentGroup, 0, len(groups)-1)
				wantComments = append(wantComments, groups[:selected]...)
				wantComments = append(wantComments, groups[selected+1:]...)
				wantCap = len(wantComments)
			}
		}
		var gotBody *ast.BlockStmt
		var gotComments []*ast.CommentGroup
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			gotBody, gotComments = stripOutputComment(body, groups)
			return
		}()
		if failed != wantFailed {
			t.Fatalf("panic=%v want %v", failed, wantFailed)
		}
		if !slices.Equal(original, groups[:cap(groups)]) {
			t.Fatal("original comment backing mutated")
		}
		if body != nil && (body.Lbrace != originalBody.Lbrace || body.Rbrace != originalBody.Rbrace ||
			len(body.List) != len(originalBody.List) || cap(body.List) != cap(originalBody.List) ||
			(cap(body.List) > 0 && &body.List[:cap(body.List)][0] != &originalBody.List[:cap(originalBody.List)][0])) {
			t.Fatal("original body mutated")
		}
		if failed {
			fmt.Fprintln(w, "~panic")
			return
		}
		if copied != (body != gotBody) {
			t.Fatal("body allocation differs")
		}
		if !slices.Equal(gotComments, wantComments) || cap(gotComments) != wantCap ||
			(gotComments == nil) != (wantComments == nil) {
			t.Fatal("comment header or retained identities differ")
		}
		if cap(gotComments) > 0 && cap(groups) > 0 {
			same := &gotComments[:cap(gotComments)][0] == &groups[:cap(groups)][0]
			if same == copied {
				t.Fatal("comment backing allocation differs")
			}
		}
		state := "keep"
		if copied {
			state = "copy"
		}
		bodyWire := "nil"
		if gotBody != nil {
			if gotBody.Lbrace != left || gotBody.Rbrace != wantRight ||
				len(gotBody.List) != len(originalBody.List) || cap(gotBody.List) != cap(originalBody.List) ||
				(gotBody.List == nil) != (originalBody.List == nil) ||
				(cap(gotBody.List) > 0 && &gotBody.List[:cap(gotBody.List)][0] != &originalBody.List[:cap(originalBody.List)][0]) {
				t.Fatal("copied body braces or statement backing differ")
			}
			bodyWire = fmt.Sprintf("%d,%d,%d", gotBody.Lbrace, gotBody.Rbrace, stmtID)
		}
		commentWire := "nil"
		if gotComments != nil {
			retained := make([]string, len(gotComments))
			for i, group := range gotComments {
				retained[i] = strconv.Itoa(ids[group])
			}
			commentWire = fmt.Sprintf("%d,%s", cap(gotComments), strings.Join(retained, ","))
		}
		fmt.Fprintf(w, "~%s:%s:%s\n", state, bodyWire, commentWire)
	}
	group := func(pos token.Pos, text string) *ast.CommentGroup {
		return &ast.CommentGroup{List: []*ast.Comment{{Slash: pos, Text: text}}}
	}
	bad := &ast.CommentGroup{List: []*ast.Comment{{Slash: 100, Text: "// output:"}, nil, {Slash: 125, Text: "// end"}}}
	output := group(100, "// Output: text")
	plain := group(150, "// ordinary")
	body := &ast.BlockStmt{Lbrace: 50, Rbrace: 500, List: append(make([]ast.Stmt, 0, 3), &ast.EmptyStmt{Semicolon: 60})}
	noRight := &ast.BlockStmt{Lbrace: 50, List: []ast.Stmt{&ast.EmptyStmt{Semicolon: 300}}}
	run(nil, []*ast.CommentGroup{output}, 3)
	run(body, nil, 0)
	run(body, []*ast.CommentGroup{}, 4)
	run(body, []*ast.CommentGroup{output}, 4)
	run(body, []*ast.CommentGroup{output, plain}, 2)
	run(body, []*ast.CommentGroup{plain, output}, 2)
	run(body, []*ast.CommentGroup{output, output}, 0)
	run(body, []*ast.CommentGroup{output, group(499, "// outside"), group(140, "// output: unreachable")}, 1)
	run(body, []*ast.CommentGroup{group(30, "// before"), group(80, "/* UNORDERED OuTpUT: value */")}, 2)
	run(body, []*ast.CommentGroup{bad}, 2)
	run(body, []*ast.CommentGroup{bad, plain}, 2)
	run(noRight, []*ast.CommentGroup{output}, 1)
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		fragments := []string{"Output:", "output:", "Unordered Output:", "Unordered  output:", "unordered\toutput:", "outpuT", "output :", "not output:", "\u2002Output:", "\v\f Output:", " Output:"}
		for range 20000 {
			b := body
			switch rng.IntN(10) {
			case 0:
				b = nil
			case 1:
				b = noRight
			}
			groups := make([]*ast.CommentGroup, rng.IntN(7))
			if len(groups) == 0 && rng.IntN(2) == 0 {
				groups = nil
			}
			for i := range groups {
				if i > 0 && rng.IntN(7) == 0 {
					groups[i] = groups[rng.IntN(i)]
					continue
				}
				if rng.IntN(25) == 0 {
					groups[i] = bad
					continue
				}
				pos := token.Pos(25 + rng.IntN(520))
				payload := make([]byte, rng.IntN(16))
				for j := range payload {
					payload[j] = byte(rng.Uint32())
				}
				text := fragments[rng.IntN(len(fragments))] + string(payload)
				if rng.IntN(3) == 0 {
					groups[i] = group(pos, "/* "+text+" */")
				} else {
					groups[i] = group(pos, "// "+text)
				}
			}
			run(b, groups, rng.IntN(5))
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
