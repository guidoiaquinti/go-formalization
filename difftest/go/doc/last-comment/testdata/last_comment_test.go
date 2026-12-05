package doc

import (
	"encoding/json"
	"go/ast"
	"go/token"
	"os"
	"testing"
)

func TestGoLeanDocLastComment(t *testing.T) {
	type span struct{ Start, Stop int }
	var cases []struct {
		Block  *span
		Groups []span
		Want   int
	}
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_LAST_COMMENT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for row, fixture := range cases {
		var block *ast.BlockStmt
		if b := fixture.Block; b != nil {
			block = &ast.BlockStmt{Lbrace: token.Pos(b.Start), Rbrace: token.Pos(b.Stop - 1)}
			if block.Pos() != token.Pos(b.Start) || block.End() != token.Pos(b.Stop) {
				t.Fatalf("case %d: unexpected native block bounds", row)
			}
		}
		var groups []*ast.CommentGroup
		if fixture.Groups != nil {
			groups = make([]*ast.CommentGroup, len(fixture.Groups))
		}
		for i, g := range fixture.Groups {
			list := []*ast.Comment{{Slash: token.Pos(g.Start), Text: "//"}}
			if g.Stop > g.Start+2 {
				list = append(list, &ast.Comment{Slash: token.Pos(g.Stop - 2), Text: "//"})
			}
			groups[i] = &ast.CommentGroup{List: list}
			if groups[i].Pos() != token.Pos(g.Start) || groups[i].End() != token.Pos(g.Stop) {
				t.Fatalf("case %d group %d: unexpected native comment bounds", row, i)
			}
		}
		wantIndex := 0
		var wantGroup *ast.CommentGroup
		if fixture.Want >= 0 {
			wantIndex = fixture.Want
			wantGroup = groups[wantIndex]
		}
		i, group := lastComment(block, groups)
		if i != wantIndex || group != wantGroup {
			t.Fatalf("case %d: got index %d, group %p; want index %d, group %p (%+v)",
				row, i, group, wantIndex, wantGroup, fixture)
		}
	}
	t.Logf("%d pinned lastComment cases", len(cases))
}
