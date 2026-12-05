package doc

import (
	"bufio"
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type leanImportSample struct {
	pos, end, commentEnd token.Pos
	kind, comment        int
}

func TestGoLeanImportGroupStarts(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_IMPORT_GROUP_STARTS_ROWS"))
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
	run := func(samples []leanImportSample, nonnil bool) {
		fmt.Fprint(w, strconv.IntSize)
		var imports []*ast.ImportSpec
		if nonnil {
			imports = make([]*ast.ImportSpec, 0, len(samples))
		}
		identities := map[*ast.ImportSpec]int{}
		type positionRow struct {
			identity           int
			pos, end           token.Pos
			posValid, endValid bool
		}
		var rows []positionRow
		for i, s := range samples {
			spec := &ast.ImportSpec{Path: &ast.BasicLit{ValuePos: s.pos, ValueEnd: s.end}}
			position, end := s.pos, s.end
			if end == 0 {
				end = position
			}
			posValid, endValid := true, true
			switch s.kind {
			case 1:
				spec = nil
				posValid = false
				endValid = false
			case 2:
				spec.Path = nil
				spec.Name = &ast.Ident{NamePos: s.pos}
				endValid = false
			case 3:
				spec.Path = nil
				posValid = false
				endValid = false
			case 4:
				spec.Name = &ast.Ident{NamePos: s.pos}
				spec.Path.ValuePos = s.pos + 1
				if s.end == 0 {
					end = s.pos + 1
				}
			case 5:
				spec.EndPos = s.end
				spec.Path.ValueEnd = s.pos + 1
				if s.end == 0 && s.pos+1 != 0 {
					end = s.pos + 1
				}
			}
			if spec != nil {
				switch s.comment {
				case 1:
					spec.Comment = &ast.CommentGroup{List: []*ast.Comment{{Slash: 1, Text: "// ignored"}, {Slash: s.commentEnd}}}
				case 2:
					spec.Comment = &ast.CommentGroup{}
				case 3:
					spec.Comment = &ast.CommentGroup{List: []*ast.Comment{nil}}
				}
				identities[spec] = i + 1
			}
			imports = append(imports, spec)
			fmt.Fprintf(w, " %d %d %d %d %d %d", bit(posValid), position, bit(endValid), end, s.comment, s.commentEnd)
			if s.comment == 1 {
				end = s.commentEnd
			}
			if s.comment >= 2 {
				endValid = false
			}
			rows = append(rows, positionRow{i + 1, position, end, posValid, endValid})
		}
		original := slices.Clone(imports)
		var selectIDs []int
		var selectPositions []token.Pos
		bad := false
		for _, row := range rows {
			if !row.posValid || !row.endValid {
				bad = true
			}
		}
		if !bad {
			slices.SortFunc(rows, func(a, b positionRow) int { return cmp.Compare(a.pos, b.pos) })
			for i, row := range rows {
				before := token.Pos(-2)
				if i > 0 {
					before = rows[i-1].end
				}
				// An unsigned difference followed by a native signed reinterpretation.
				if int(uint(row.pos)-uint(before)) > 2 {
					selectIDs = append(selectIDs, row.identity)
					selectPositions = append(selectPositions, row.pos)
				}
			}
		}
		var gotHelper []*ast.ImportSpec
		helperPanic := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			gotHelper = findImportGroupStarts1(imports)
			return
		}()
		var gotPublic []token.Pos
		publicPanic := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			gotPublic = findImportGroupStarts(imports)
			return
		}()
		if helperPanic != bad || publicPanic != bad {
			t.Fatalf("helper/public panic %v/%v, expected %v", helperPanic, publicPanic, bad)
		}
		if !slices.Equal(original, imports) {
			t.Fatal("the input slice was mutated")
		}
		if bad {
			fmt.Fprintln(w, "~panic|panic")
			return
		}
		ids := make([]int, len(gotHelper))
		for i, spec := range gotHelper {
			ids[i] = identities[spec]
		}
		if !slices.Equal(ids, selectIDs) || !slices.Equal(gotPublic, selectPositions) ||
			(gotHelper == nil) != (len(selectIDs) == 0) || gotPublic == nil {
			t.Fatalf("got helper IDs %v and positions %v, expected %v and %v, samples %+v", ids, gotPublic, selectIDs, selectPositions, samples)
		}
		helperWire := "nil"
		if gotHelper != nil {
			values := make([]string, len(ids))
			for i, id := range ids {
				values[i] = strconv.Itoa(id)
			}
			helperWire = "ok:" + strings.Join(values, ",")
		}
		values := make([]string, len(gotPublic))
		for i, pos := range gotPublic {
			values[i] = strconv.Itoa(int(pos))
		}
		fmt.Fprintf(w, "~%s|ok:%s\n", helperWire, strings.Join(values, ","))
	}
	run(nil, false)
	run(nil, true)
	run([]leanImportSample{{pos: 0}}, true)
	run([]leanImportSample{{pos: 1}}, true)
	run([]leanImportSample{{pos: 8, end: 12}, {pos: 1, end: 3}, {pos: 5, end: 6}}, true)
	run([]leanImportSample{{pos: 1, end: 4, comment: 1, commentEnd: 12}, {pos: 14, end: 16}, {pos: 19, end: 20}}, true)
	run([]leanImportSample{{pos: math.MaxInt, end: math.MinInt}}, true)
	run([]leanImportSample{{pos: math.MinInt, end: math.MaxInt}, {pos: 3, end: 8}}, true)
	run([]leanImportSample{{kind: 1}}, true)
	run([]leanImportSample{{kind: 2, pos: 12, comment: 1, commentEnd: 15}}, true)
	run([]leanImportSample{{pos: 1, end: 2, comment: 2}}, true)
	ties := make([]leanImportSample, 30)
	for i := range ties {
		ties[i] = leanImportSample{pos: token.Pos(3 - (i % 3)), end: token.Pos(2*i - 20)}
	}
	run(ties, true)
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for seq := range 20000 {
			n := rng.IntN(10)
			if seq%20 == 0 {
				n = 13 + rng.IntN(48)
			}
			samples := make([]leanImportSample, n)
			for i := range samples {
				s := &samples[i]
				s.pos = token.Pos(rng.IntN(20) - 4)
				if rng.IntN(7) == 0 {
					s.pos = token.Pos(rng.Uint64())
				}
				s.end = s.pos + token.Pos(rng.IntN(11)-2)
				s.commentEnd = s.end + token.Pos(rng.IntN(5))
				if rng.IntN(3) == 0 {
					s.comment = 1
				}
				if rng.IntN(35) == 0 {
					s.comment = 2 + rng.IntN(2)
				}
				s.kind = []int{0, 0, 0, 4, 5}[rng.IntN(5)]
				if rng.IntN(40) == 0 {
					s.kind = 1 + rng.IntN(3)
				}
			}
			run(samples, rng.IntN(2) == 0)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
