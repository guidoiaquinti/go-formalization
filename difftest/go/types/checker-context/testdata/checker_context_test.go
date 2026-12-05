package types

import (
	"fmt"
	"go/token"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanCheckerContext(t *testing.T) {
	var rows strings.Builder
	func() {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("expected runtime.Error from a nil checker")
			}
		}()
		var missing *Checker
		missing.context()
	}()
	fmt.Fprintln(&rows, "-1|panic")

	record := func(a, b int, schedule []int) {
		initial := []*Context{NewContext(), NewContext(), {}}
		for id, ctx := range initial[:2] {
			marker := 11 * (id + 1)
			ctx.nextID = marker
			ctx.originIDs[Typ[String]] = marker
			ctx.typeMap["supplied"] = []ctxtEntry{{orig: Typ[String]}}
		}
		ids := map[*Context]int{initial[0]: 0, initial[1]: 1, initial[2]: 2}
		checkers := make([]*Checker, 0, 2)
		for _, kind := range []int{a, b} {
			var check *Checker
			if kind == 0 {
				check = new(Checker)
			} else {
				config := &Config{}
				if kind >= 2 {
					config.Context = initial[kind-2]
				}
				check = NewChecker(config, token.NewFileSet(), NewPackage("fixture", "fixture"), nil)
				if check.ctxt != config.Context {
					t.Fatalf("checker %d begins with the wrong context pointer", kind)
				}
			}
			checkers = append(checkers, check)
		}

		fmt.Fprintf(&rows, "%d %d", a, b)
		codes := make([]string, 0, len(schedule))
		for _, index := range schedule {
			fmt.Fprintf(&rows, " %d", index)
			before := checkers[index].ctxt
			ctx := checkers[index].context()
			if ctx == nil || checkers[index].ctxt != ctx {
				t.Fatal("context returned a nil or unstored pointer")
			}
			id, known := ids[ctx]
			if before == nil {
				if known || ctx.nextID != 0 || ctx.typeMap == nil || ctx.originIDs == nil ||
					len(ctx.typeMap) != 0 || len(ctx.originIDs) != 0 {
					t.Fatal("lazy context was not freshly initialized")
				}
				id = len(ids)
				ids[ctx] = id
				ctx.nextID = 100 + id
				ctx.originIDs[Typ[Int]] = id
				ctx.typeMap["fresh"] = []ctxtEntry{{orig: Typ[Int]}}
			} else if !known || ctx != before {
				t.Fatal("context replaced the initial pointer")
			}
			if id >= 3 && (ctx.nextID != 100+id || ctx.originIDs[Typ[Int]] != id ||
				len(ctx.typeMap["fresh"]) != 1 || ctx.typeMap["fresh"][0].orig != Typ[Int]) {
				t.Fatal("context did not preserve the earlier initialization")
			}
			codes = append(codes, strconv.Itoa(id))
		}
		for id, ctx := range initial[:2] {
			marker := 11 * (id + 1)
			entry := ctx.typeMap["supplied"]
			if ctx.nextID != marker || len(ctx.originIDs) != 1 || ctx.originIDs[Typ[String]] != marker ||
				len(ctx.typeMap) != 1 || len(entry) != 1 || entry[0].orig != Typ[String] {
				t.Fatal("context changed supplied state")
			}
		}
		if initial[2].nextID != 0 || initial[2].typeMap != nil || initial[2].originIDs != nil {
			t.Fatal("context initialized a supplied zero-value context")
		}
		fmt.Fprintf(&rows, "|%s\n", strings.Join(codes, ","))
	}
	for a := range 5 {
		for b := range 5 {
			for length := range 5 {
				for code := range 1 << length {
					schedule := make([]int, length)
					for i := range schedule {
						schedule[i] = code >> i & 1
					}
					record(a, b, schedule)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CHECKER_CONTEXT_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
