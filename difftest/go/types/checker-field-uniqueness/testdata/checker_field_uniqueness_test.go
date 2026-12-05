package types

import (
	"bufio"
	"fmt"
	"go/token"
	. "internal/types/errors"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerFieldUniqueness(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_FIELD_UNIQUENESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	source := fs.AddFile("members.go", -1, 200)
	pkg, foreign := NewPackage("probe/fields", "fields"), NewPackage("probe/foreign", "foreign")
	embedded := NewNamed(NewTypeName(token.NoPos, pkg, "E", nil), NewStruct(nil, nil), nil)
	var diagnostics []Error
	check := NewChecker(&Config{Error: func(err error) {
		diagnostics = append(diagnostics, err.(Error))
	}}, fs, pkg, nil)
	names := map[string]int{"F": 1, "f": 2, "G": 3, "E": 4}
	type fieldSpec struct {
		name      string
		pkg       *Package
		typ       Type
		embedding bool
	}
	fields := []fieldSpec{
		{"F", pkg, Typ[Int], false}, {"F", foreign, Typ[Int], false},
		{"f", pkg, Typ[Int], false}, {"f", foreign, Typ[Int], false},
		{"G", pkg, Typ[Int], false}, {"_", pkg, Typ[Int], false},
		{"E", pkg, embedded, true},
	}
	methodNames := []string{"E", "G", "f", "F"}
	emitMember := func(obj Object) {
		kind := 2
		switch {
		case obj.Name() == "_":
			kind = 0
		case obj.Exported():
			kind = 1
		}
		pkgID := 0
		if obj.Pkg() == foreign {
			pkgID = 1
		}
		at := -1
		if obj.Pos().IsValid() {
			at = fs.Position(obj.Pos()).Offset
		}
		fmt.Fprintf(rows, " %d %d %d %d", kind, names[obj.Name()], pkgID, at)
	}
	run := func(isStruct bool, mask int, fieldSpecs []fieldSpec, positioned bool) {
		t.Helper()
		var members []*Var
		byPos := map[token.Pos]string{}
		for i, spec := range fieldSpecs {
			pos := token.NoPos
			if positioned {
				pos = source.Pos(20 + i*7)
				byPos[pos] = spec.name
			}
			members = append(members, NewField(pos, spec.pkg, spec.name, spec.typ, spec.embedding))
		}
		var under Type = Typ[Int]
		kind := 0
		if isStruct {
			under = NewStruct(members, nil)
			kind = 1
		}
		named := NewNamed(NewTypeName(token.NoPos, pkg, "Base", nil), under, nil)
		receiver := NewVar(token.NoPos, pkg, "base", named)
		for index, name := range methodNames {
			if mask&(1<<index) == 0 {
				continue
			}
			pos := source.Pos(100 + index*11)
			byPos[pos] = name
			named.AddMethod(NewFunc(pos, pkg, name, NewSignatureType(receiver, nil, nil, nil, nil, false)))
		}
		nmethods := named.NumMethods()
		fmt.Fprintf(rows, "%d %d", kind, nmethods)
		for i := 0; i < nmethods; i++ {
			emitMember(named.Method(i))
		}
		for _, field := range members {
			emitMember(field)
		}
		check.checkFieldUniqueness(named)
		if named.Underlying() != under || named.NumMethods() != nmethods {
			t.Fatal("field check altered type or method set")
		}
		report := make([]string, 0, len(diagnostics))
		for _, d := range diagnostics {
			name := byPos[d.Pos]
			label := ""
			switch {
			case d.Msg == "field and method with the same name "+name:
				label = "M"
			case strings.TrimSpace(d.Msg) == "other declaration of "+name:
				label = "F"
			}
			if d.go116code != DuplicateFieldAndMethod || name == "" || label == "" {
				t.Fatalf("unexpected field diagnostic %v", d)
			}
			report = append(report, fmt.Sprintf("%s@%d", label, fs.Position(d.Pos).Offset))
		}
		fmt.Fprintf(rows, "|%s\n", strings.Join(report, ","))
		diagnostics = diagnostics[:0]
		check.firstErr = nil
	}
	for mask := 0; mask < 1<<len(methodNames); mask++ {
		run(false, mask, nil, true)
		for _, positioned := range []bool{false, true} {
			run(true, mask, nil, positioned)
			for _, first := range fields {
				run(true, mask, []fieldSpec{first}, positioned)
				for _, second := range fields {
					if first.name != "_" && Id(first.pkg, first.name) == Id(second.pkg, second.name) {
						continue // NewStruct requires distinct nonblank field names.
					}
					run(true, mask, []fieldSpec{first, second}, positioned)
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
