package types

import (
	"bufio"
	"fmt"
	"go/token"
	. "internal/types/errors"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerDeclareSet(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_DECLARE_SET"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	source := fs.AddFile("fields.go", -1, 200)
	pkg := NewPackage("probe/sets", "sets")
	samePath := NewPackage(pkg.Path(), "sets")
	foreign := NewPackage("probe/another", "another")
	var diagnostics []Error
	check := NewChecker(&Config{Error: func(err error) {
		diagnostics = append(diagnostics, err.(Error))
	}}, fs, pkg, nil)
	type spec struct {
		name       string
		pkg        *Package
		positioned bool
	}
	var choices []spec
	for _, name := range []struct {
		spelling string
		owner    *Package
	}{
		{"F", pkg}, {"F", foreign}, {"f", pkg}, {"f", samePath}, {"f", foreign}, {"G", pkg},
	} {
		for _, positioned := range []bool{false, true} {
			choices = append(choices, spec{name.spelling, name.owner, positioned})
		}
	}
	names := map[string]int{"F": 1, "f": 2, "G": 3}
	run := func(initialized bool, items []spec) {
		t.Helper()
		var set objset
		flag := 0
		if initialized {
			set = objset{}
			flag = 1
		}
		fmt.Fprintf(rows, "%d", flag)
		ids := map[Object]int{}
		snapshot := func() string {
			members := make([]int, 0, len(set))
			for _, obj := range set {
				member := ids[obj]
				if member == 0 {
					t.Fatalf("unexpected object in set: %v", obj)
				}
				members = append(members, member)
			}
			slices.Sort(members)
			fields := make([]string, len(members))
			for i, id := range members {
				fields[i] = strconv.Itoa(id)
			}
			return fmt.Sprintf("%t:%s", set != nil, strings.Join(fields, ","))
		}
		var steps []string
		for i, in := range items {
			position, offset := token.NoPos, -1
			if in.positioned {
				offset = 20 + i*7
				position = source.Pos(offset)
			}
			callSite := 100 + i*11
			obj := NewField(position, in.pkg, in.name, Typ[Int], false)
			ids[obj] = i + 1
			path := 0
			if obj.Exported() {
				path = -1
			} else if obj.Pkg() == foreign {
				path = 1
			}
			fmt.Fprintf(rows, " %d %d %d %d %d", names[obj.Name()], path, ids[obj], offset, callSite)
			ok := check.declareInSet(&set, source.Pos(callSite), obj)
			var report []string
			for i, d := range diagnostics {
				label, message := "M", in.name+" redeclared"
				if i != 0 {
					label, message = "F", "other declaration of "+in.name
				}
				if d.go116code != DuplicateDecl || strings.TrimSpace(d.Msg) != message {
					t.Fatalf("unexpected declaration diagnostic %v", d)
				}
				report = append(report, fmt.Sprintf("%s@%d", label, fs.Position(d.Pos).Offset))
			}
			steps = append(steps, fmt.Sprintf("%t:%s:%s", ok, snapshot(), strings.Join(report, ",")))
			diagnostics = diagnostics[:0]
			check.firstErr = nil
		}
		steps = append(steps, snapshot())
		fmt.Fprintf(rows, "|%s\n", strings.Join(steps, ";"))
	}
	for _, init := range []bool{false, true} {
		run(init, nil)
		for _, a := range choices {
			run(init, []spec{a})
			for _, b := range choices {
				run(init, []spec{a, b})
				for _, c := range choices {
					run(init, []spec{a, b, c})
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
