package compare

import (
	"cmd/compile/internal/base"
	"cmd/compile/internal/types"
	"cmd/internal/src"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanComparisonCost(t *testing.T) {
	specimens := []*types.Type{
		types.Types[types.TUINT8], types.Types[types.TINT64], types.Types[types.TSTRING], types.NewInterface(nil),
		types.Types[types.TCOMPLEX64], types.Types[types.TFLOAT64], types.NewArray(types.Types[types.TUINT8], 2),
		types.NewArray(types.NewInterface(nil), 2), types.NewArray(types.NewInterface(nil), 0),
	}
	f, err := os.Open(os.Getenv("GOLEAN_COMPARE_COST"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	pkg := types.NewPkg("samples", "samples")
	for i := 0; ; i++ {
		var row struct {
			Tag, Merge, Strict, Reg int
			Fields                  []int
			Want                    string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		base.Ctxt.Arch.CanMergeLoads = row.Merge != 0
		base.Ctxt.Arch.Alignment = int8(1 + row.Strict*7)
		types.RegSize = row.Reg
		tag := specimens[row.Tag]
		f := make([]*types.Field, len(row.Fields))
		for j, code := range row.Fields {
			name := fmt.Sprintf("F%d", j)
			if code%2 != 0 {
				name = "_"
			}
			f[j] = types.NewField(src.NoXPos, pkg.Lookup(name), specimens[code/2])
		}
		structure := types.NewStruct(f)
		_ = structure.Size()
		var run []string
		for j := range f {
			size, next := Memrun(structure, j)
			cost, bytes, end := eqStructFieldCost(structure, j)
			run = append(run, fmt.Sprintf("%d,%d:%d,%d,%d", size, next, cost, bytes, end))
		}
		got := fmt.Sprintf("%t|%t,%t|%d|%d|%s", IsRegularMemory(tag), EqCanPanic(tag), EqCanPanic(structure),
			calculateCostForType(tag), EqStructCost(structure), strings.Join(run, "/"))
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q Lean %q", i, row, got, row.Want)
		}
	}
}
