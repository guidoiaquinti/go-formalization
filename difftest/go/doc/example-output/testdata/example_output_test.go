package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/token"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"unicode"
)

func leanExampleOutputPrefix(text string) (string, bool, bool) {
	line := strings.TrimLeft(text, "\t\n\v\f\r ")
	ascii := strings.Map(func(r rune) rune {
		if 'A' <= r && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}, line)
	// Only the prefix is read from the folded copy. Slice the original bytes.
	for _, marker := range []string{"output:", "unordered output:"} {
		if strings.HasPrefix(ascii, marker) {
			body := strings.TrimPrefix(strings.TrimLeft(line[len(marker):], " "), "\n")
			return body, marker != "output:", true
		}
	}
	return "", false, false
}

func TestGoLeanExampleOutput(t *testing.T) {
	for _, letter := range "unorderedoutput" {
		for fold := unicode.SimpleFold(letter); fold != letter; fold = unicode.SimpleFold(fold) {
			if fold != unicode.ToUpper(letter) {
				t.Fatalf("non-ASCII regex fold partner %U for %c", fold, letter)
			}
		}
	}
	f, err := os.Create(os.Getenv("GOLEAN_DOC_EXAMPLE_OUTPUT_ROWS"))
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
	run := func(block *ast.BlockStmt, groups ...*ast.CommentGroup) {
		var start, stop token.Pos
		if block != nil {
			start, stop = block.Pos(), block.End()
		}
		fmt.Fprintf(w, "%d %d %d %d", bit(block != nil), start, stop, len(groups))
		var selected *ast.CommentGroup
		var wantText string
		wantFailed := false
		active := block != nil
		for _, group := range groups {
			var text string
			failed := func() (failed bool) {
				defer func() { failed = recover() != nil }()
				text = group.Text()
				return
			}()
			pos, end := group.Pos(), group.End()
			fmt.Fprintf(w, " %d %d %d %d", pos, end, bit(!failed), len(text))
			for i := range len(text) {
				fmt.Fprintf(w, " %d", text[i])
			}
			if active && pos >= start {
				if end > stop {
					active = false
				} else {
					selected = group
					wantText = text
					wantFailed = failed
				}
			}
		}
		wantOutput, wantUnordered, wantOK := "", false, false
		if selected != nil && !wantFailed {
			wantOutput, wantUnordered, wantOK = leanExampleOutputPrefix(wantText)
		}
		var output string
		var unordered, ok bool
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			output, unordered, ok = exampleOutput(block, groups)
			return
		}()
		if failed != wantFailed || !failed && (output != wantOutput || unordered != wantUnordered || ok != wantOK) {
			t.Fatalf("last Text=%q: got %q unordered=%v ok=%v panic=%v, expected %q/%v/%v/%v",
				wantText, output, unordered, ok, failed, wantOutput, wantUnordered, wantOK, wantFailed)
		}
		if failed {
			fmt.Fprintln(w, "~panic")
			return
		}
		fmt.Fprintf(w, "~%d:%d:", bit(ok), bit(unordered))
		for i := range len(output) {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprint(w, output[i])
		}
		fmt.Fprintln(w)
	}
	group := func(pos token.Pos, lines ...string) *ast.CommentGroup {
		result := new(ast.CommentGroup)
		for i, line := range lines {
			result.List = append(result.List, &ast.Comment{Slash: pos + token.Pos(i*20), Text: line})
		}
		return result
	}
	body := &ast.BlockStmt{Lbrace: 50, Rbrace: 500}
	bad := group(75, "// Output:", "// final")
	bad.List = slicesInsertNil(bad.List)
	run(nil, group(75, "// Output: text"))
	run(body)
	run(body, group(75, "// Output:"))
	run(body, group(75, "/* \vUnOrDeReD OuTpUt:  \n\t first\n\n second */"))
	run(body, group(75, "// Output: \tcontent"))
	run(body, group(75, "// ıOutput: invalid"))
	run(body, group(75, "// Output: early"), group(100, "// prose"))
	run(body, group(75, "// unordered\toutput: invalid"))
	run(body, group(75, "// Output: retained"), group(499, "// outside"), group(100, "// Output: unreachable"))
	run(body, group(45, "// Output: too early"), group(75, "// Output: \xff\x00"))
	run(body, bad)
	run(body, bad, group(110, "// output: handles malformed earlier text"))
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		prefixes := []string{"Output:", "output:", "uNoRdErEd OutPuT:", "UNORDERED OUTPUT:", "Unordered  output:", "unordered\toutput:", "outpuT", "output :", "not output:", "\u2002Output:", "\v\f Output:", " Output:"}
		spaces := []string{"", " ", "  ", "\t", " \t", "\n", "\r\n", "\n\n"}
		for range 20000 {
			current := body
			if rng.IntN(10) == 0 {
				current = nil
			}
			groups := make([]*ast.CommentGroup, rng.IntN(7))
			for i := range groups {
				pos := token.Pos(25 + rng.IntN(520))
				payload := make([]byte, rng.IntN(16))
				for j := range payload {
					payload[j] = byte(rng.Uint32())
				}
				line := prefixes[rng.IntN(len(prefixes))] + spaces[rng.IntN(len(spaces))] + string(payload)
				if rng.IntN(3) == 0 {
					groups[i] = group(pos, "/*"+line+"*/")
				} else {
					groups[i] = group(pos, "// "+line)
					if rng.IntN(4) == 0 {
						groups[i].List = append(groups[i].List, &ast.Comment{Slash: pos + 30, Text: "// second"})
					}
				}
				if rng.IntN(20) == 0 && len(groups[i].List) == 2 {
					groups[i].List = slicesInsertNil(groups[i].List)
				}
			}
			run(current, groups...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}

func slicesInsertNil(comments []*ast.Comment) []*ast.Comment {
	return []*ast.Comment{comments[0], nil, comments[1]}
}
