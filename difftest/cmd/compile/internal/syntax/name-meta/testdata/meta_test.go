package syntax

import (
	"encoding/gob"
	"fmt"
	"go/constant"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type goLeanMetaType struct{ id int }

func (t *goLeanMetaType) String() string   { panic("unexpected type formatting") }
func (t *goLeanMetaType) Underlying() Type { panic("unexpected underlying type lookup") }

func TestGoLeanSyntaxNameMetadata(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_SYNTAX_NAME_META"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	baseA, baseB := NewFileBase("same.go"), NewFileBase("same.go")
	positions := []Pos{{}, MakePos(baseA, 3, 7), MakePos(baseB, 3, 7), MakePos(baseA, 3, 8)}
	types := []Type{nil, &goLeanMetaType{1}, &goLeanMetaType{2}}
	values := []constant.Value{nil, constant.MakeInt64(5), constant.MakeString("5")}
	wireInfo := func(info TypeAndValue) string {
		return fmt.Sprintf("%d:%d:%d", slices.Index(types, info.Type), slices.Index(values, info.Value), info.exprFlags)
	}
	wireName := func(n *Name) string {
		bytes := make([]string, len(n.Value))
		for i := range bytes {
			bytes[i] = strconv.Itoa(int(n.Value[i]))
		}
		return fmt.Sprintf("%d:%s:%s", slices.Index(positions, n.node.pos), strings.Join(bytes, ","), wireInfo(n.typeAndValue.tv))
	}
	for i := 0; ; i++ {
		var c struct {
			Pos, Next, Type, Value, Flags int
			Name, Want                    string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned syntax Name metadata rows", i)
				return
			}
			t.Fatal(err)
		}
		n := NewName(positions[c.Pos], c.Name)
		other := NewName(positions[c.Pos], c.Name)
		if n == nil || n == other {
			t.Fatalf("row %d did not allocate distinct nonnil nodes", i)
		}
		initial := wireName(n)
		pos := slices.Index(positions, n.node.Pos())
		info := TypeAndValue{Type: types[c.Type], Value: values[c.Value], exprFlags: exprFlags(c.Flags)}
		n.typeAndValue.SetTypeInfo(info)
		updated := wireName(n)
		read := wireInfo(n.typeAndValue.GetTypeInfo())
		n.node.SetPos(positions[c.Next])
		actual := fmt.Sprintf("%s/%d/%s/%s/%s", initial, pos, updated, read, wireName(n))
		if actual != c.Want || wireName(other) != initial {
			t.Fatalf("row %d got %q, want %q or changed distinct receiver", i, actual, c.Want)
		}
	}
}
