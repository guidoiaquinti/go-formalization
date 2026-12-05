package types

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanPackageImports(t *testing.T) {
	var rows strings.Builder
	pkg := NewPackage("example/owner", "owner")
	if got := pkg.Imports(); got != nil {
		t.Fatalf("new package imports: expected nil, got %v", got)
	}
	fmt.Fprintln(&rows, "-1|nil")
	for start := range 5 {
		for end := start; end <= 4; end++ {
			for limit := end; limit <= 4; limit++ {
				backing := make([]*Package, 4)
				for i := range backing {
					backing[i] = NewPackage(fmt.Sprintf("example/p%d", i), "p")
				}
				pkg.SetImports(backing[start:end:limit])
				got := pkg.Imports()
				if got == nil || len(got) != end-start || cap(got) != limit-start {
					t.Fatalf("slice [%d:%d:%d]: got %v with capacity %d", start, end, limit, got, cap(got))
				}
				fmt.Fprint(&rows, limit-start)
				for i := start; i < end; i++ {
					fmt.Fprintf(&rows, " %d", i)
				}
				fmt.Fprintf(&rows, "|%d", cap(got))
				for i, imported := range got {
					if imported != backing[start+i] {
						t.Fatalf("slice [%d:%d:%d] entry %d: pointer differs", start, end, limit, i)
					}
					fmt.Fprintf(&rows, ",%d", start+i)
				}
				fmt.Fprintln(&rows)
				if cap(got) > 0 {
					got[:1][0] = nil
					if backing[start] != nil {
						t.Fatalf("slice [%d:%d:%d] did not alias the backing store", start, end, limit)
					}
				}
			}
		}
	}
	func() {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("typed nil package did not panic with runtime.Error")
			}
			fmt.Fprintln(&rows, "-2|panic")
		}()
		_ = (*Package)(nil).Imports()
	}()
	if err := os.WriteFile(os.Getenv("GOLEAN_TYPES_PACKAGE_IMPORTS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
