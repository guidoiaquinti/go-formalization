package doc

import (
	"go/ast"
	"go/token"
	"slices"
	"testing"
)

func TestGoLeanImportGroupReview(t *testing.T) {
	first := &ast.ImportSpec{Path: &ast.BasicLit{ValuePos: 1}, EndPos: 4,
		Comment: &ast.CommentGroup{List: []*ast.Comment{{Slash: 6, Text: "//x"}}}}
	touching := &ast.ImportSpec{Path: &ast.BasicLit{ValuePos: 11}, EndPos: 14}
	separated := &ast.ImportSpec{Path: &ast.BasicLit{ValuePos: 17}, EndPos: 20}
	input := []*ast.ImportSpec{separated, touching, first}
	want := []*ast.ImportSpec{first, separated}
	if got := findImportGroupStarts1(input); !slices.Equal(got, want) ||
		!slices.Equal(input, []*ast.ImportSpec{separated, touching, first}) {
		t.Fatal("helper changed import identities or input ordering")
	}
	if got := findImportGroupStarts(input); !slices.Equal(got, []token.Pos{1, 17}) {
		t.Fatalf("group positions = %v, want [1 17]", got)
	}
	if findImportGroupStarts1(nil) != nil || findImportGroupStarts(nil) == nil {
		t.Fatal("empty result lost its helper/wrapper slice distinction")
	}

	mutant := func(threshold token.Pos, includeComment bool) []*ast.ImportSpec {
		previous := token.Pos(-2)
		var starts []*ast.ImportSpec
		for _, imp := range []*ast.ImportSpec{first, touching, separated} {
			if imp.Pos()-previous > threshold {
				starts = append(starts, imp)
			}
			previous = imp.End()
			if includeComment && imp.Comment != nil {
				previous = imp.Comment.End()
			}
		}
		return starts
	}
	for _, got := range [][]*ast.ImportSpec{mutant(1, true), mutant(2, false)} {
		if !slices.Equal(got, []*ast.ImportSpec{first, touching, separated}) {
			t.Fatal("gap boundary or ignored-comment mutant did not introduce the expected extra start")
		}
	}
}
