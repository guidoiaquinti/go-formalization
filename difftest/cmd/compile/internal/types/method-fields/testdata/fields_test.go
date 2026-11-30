package types

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type goLeanMethodProfile struct {
	Nil   bool
	Cap   int
	Items []int
}

func TestGoLeanMethodFields(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_METHOD_FIELDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	items := []*Field{nil, {}, {}}
	for n := 0; ; n++ {
		var row struct {
			Inputs [3]goLeanMethodProfile
			Want   string
		}
		if err := d.Decode(&row); err != nil {
			if err == io.EOF && n > 0 {
				t.Logf("%d pinned method-field rows", n)
				return
			}
			t.Fatal(err)
		}
		var inputs, originals [3][]*Field
		for i, p := range row.Inputs {
			if !p.Nil {
				inputs[i] = make([]*Field, len(p.Items), p.Cap)
				for j, id := range p.Items {
					inputs[i][j] = items[id]
				}
			}
			originals[i] = slices.Clone(inputs[i][:cap(inputs[i])])
		}
		initField := func(i int) fields {
			if len(inputs[i]) == 0 {
				return fields{}
			}
			view := inputs[i]
			return fields{s: &view}
		}
		wire := func(view []*Field) string {
			if view == nil {
				return "nil"
			}
			if len(view) == 0 {
				return "non-nil empty"
			}
			id := 0
			for i, p := range inputs {
				if len(p) != 0 && &p[0] == &view[0] {
					id = i + 1
					break
				}
			}
			cells := make([]string, len(view))
			for i, item := range view {
				cells[i] = strconv.Itoa(slices.Index(items, item))
			}
			return fmt.Sprintf("%d:%d:%s", id, cap(view), strings.Join(cells, ","))
		}
		receiver := Type{kind: TSTRUCT, methods: initField(0), allMethods: initField(1)}
		slot, direct, all := initField(0), receiver, receiver
		getFields := func(f fields) string {
			if f.s == nil {
				return "nil"
			}
			return wire(*f.s)
		}
		previous, directBefore, allBefore := getFields(slot), getFields(direct.methods), getFields(all.allMethods)
		fieldResult := wire(slot.Slice())
		directResult, allResult := wire(receiver.Methods()), wire(receiver.AllMethods())
		if previous != getFields(slot) || directBefore != getFields(receiver.methods) || allBefore != getFields(receiver.allMethods) {
			t.Fatalf("row %d modified stored slices while reading", n)
		}
		slot.Set(inputs[2])
		direct.SetMethods(inputs[2])
		all.SetAllMethods(inputs[2])
		got := strings.Join([]string{fieldResult, getFields(slot), directResult, allResult,
			getFields(direct.methods), getFields(direct.allMethods), getFields(all.methods), getFields(all.allMethods)}, "/")
		if got != row.Want {
			t.Fatalf("row %d got %q, want %q", n, got, row.Want)
		}
		if direct.kind != TSTRUCT || all.kind != TSTRUCT || receiver.kind != TSTRUCT {
			t.Fatalf("row %d modified type kind", n)
		}
		for i, p := range inputs {
			if !slices.Equal(p[:cap(p)], originals[i]) {
				t.Fatalf("row %d modified backing %d", n, i)
			}
		}
	}
}
