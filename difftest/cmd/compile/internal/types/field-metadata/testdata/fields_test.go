package types

import (
	"bufio"
	"cmd/internal/src"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypeFields(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_TYPE_FIELDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	elements := []*Type{NewStruct(nil), newType(TUINT8), newType(TINT64), newType(TINT64)}
	widths := [4]int64{0, 1, 8, 8}
	for i, typ := range elements {
		typ.width = widths[i]
	}
	ids := map[*Type]int{elements[0]: 0, elements[1]: 1, elements[2]: 2, elements[3]: 3}
	typeID := func(typ *Type) int {
		id, found := ids[typ]
		if !found {
			t.Fatal("unexpected field type identity")
		}
		return id
	}
	for row := 0; ; row++ {
		var c struct {
			V    [8]int
			Want string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned field metadata rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		v := c.V
		typ := elements[v[1]]
		original := NewField(src.NoXPos, &Sym{Name: "sample"}, typ)
		original.Offset, original.flags, original.Note = int64(v[2]), bitset8(v[0]), "annotation"
		copyValue := original.Copy()
		if copyValue == original || *copyValue != *original {
			t.Fatalf("row %d: field copy identity or metadata mismatch", row)
		}
		ddd, nointerface := *original, *original
		ddd.SetIsDDD(v[6] != 0)
		nointerface.SetNointerface(v[6] != 0)
		dddUnflagged, nointerfaceUnflagged := ddd, nointerface
		dddUnflagged.flags, nointerfaceUnflagged.flags = original.flags, original.flags
		if dddUnflagged != *original || nointerfaceUnflagged != *original {
			t.Fatalf("row %d: a flag setter changed other field metadata", row)
		}
		fieldWire := func(field *Field) string {
			return fmt.Sprintf("0:%d:%s:%d:%d:%d", typeID(field.Type), field.Sym.Name, field.Offset, field.Type.width, field.flags)
		}
		entries := make([]*Field, v[3], v[4])
		resultTypes := make([]*Type, len(entries))
		fieldIDs := make(map[*Field]int, len(entries))
		for i := range entries {
			element := elements[(v[1]+i)%len(elements)]
			x := NewField(src.NoXPos, &Sym{Name: fmt.Sprintf("f%d", i)}, element)
			x.Offset = int64(v[2] + 16*i)
			entries[i], resultTypes[i], fieldIDs[x] = x, element, i
		}
		structure, tuple, results := NewStruct(entries), NewTuple(typ, elements[(v[1]+1)%len(elements)]), newResults(resultTypes)
		fields := structure.Fields()
		fieldTokens := make([]string, len(fields))
		for i, field := range fields {
			id, ok := fieldIDs[field]
			if !ok {
				t.Fatalf("row %d: unknown field pointer", row)
			}
			fieldTokens[i] = strconv.Itoa(id)
		}
		selected, fieldType, resultType, offset, name := "-", "-", "-", "-", "-"
		if len(entries) != 0 {
			if &fields[0] != &entries[0] {
				t.Fatalf("row %d: Fields changed slice backing", row)
			}
			i := v[5]
			got := structure.Field(i)
			if got != entries[i] {
				t.Fatalf("row %d: Field lost element identity", row)
			}
			selected = strconv.Itoa(fieldIDs[got])
			fieldType = strconv.Itoa(typeID(structure.FieldType(i)))
			resultType = strconv.Itoa(typeID(results.FieldType(i)))
			offset = strconv.FormatInt(structure.FieldOff(i), 10)
			name = structure.FieldName(i)
		}
		got := strings.Join([]string{fieldWire(copyValue), strconv.FormatInt(original.End(), 10), strconv.FormatBool(original.IsDDD()),
			strconv.FormatBool(original.Nointerface()), fieldWire(&ddd), fieldWire(&nointerface),
			fmt.Sprintf("%t:%d:%s", fields == nil, cap(fields), strings.Join(fieldTokens, ",")), selected,
			fmt.Sprintf("%d:%d", structure.NumFields(), results.NumFields()),
			fmt.Sprintf("%s:%d:%s", fieldType, typeID(tuple.FieldType(v[7])), resultType), offset, name}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
