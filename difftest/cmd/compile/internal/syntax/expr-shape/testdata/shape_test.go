package syntax

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func shape(tags []int, id int, ids map[Expr]int) Expr {
	if id > len(tags) {
		return nil
	}
	var result Expr
	tag := tags[id-1]
	switch tag {
	case 0:
		return nil
	case 1:
		result = &BasicLit{}
	case 2:
		result = &CompositeLit{}
	case 3:
		result = &FuncLit{}
	case 4:
		result = &SliceExpr{}
	case 5:
		result = &AssertExpr{}
	case 6:
		result = &TypeSwitchGuard{}
	case 7:
		result = &CallExpr{}
	case 8:
		result = &ArrayType{}
	case 9:
		result = &StructType{}
	case 10:
		result = &FuncType{}
	case 11:
		result = &InterfaceType{}
	case 12:
		result = &SliceType{}
	case 13:
		result = &MapType{}
	case 14:
		result = &ChanType{}
	case 15:
		result = &BadExpr{}
	case 16:
		result = &Name{}
	case 17:
		result = &KeyValueExpr{}
	case 18:
		result = &SelectorExpr{}
	case 19:
		result = &DotsType{}
	case 20:
		result = &ParenExpr{X: shape(tags, 2*id, ids)}
	case 21, 22, 23:
		ops := [...]Operator{Mul, Tilde, Add}
		result = &Operation{Op: ops[tag-21], X: shape(tags, 2*id, ids), Y: shape(tags, 2*id+1, ids)}
	case 24:
		result = &IndexExpr{X: shape(tags, 2*id, ids), Index: shape(tags, 2*id+1, ids)}
	case 25:
		result = &ListExpr{}
	case 26:
		result = &ListExpr{ElemList: make([]Expr, 0, 2)}
	case 27:
		items := make([]Expr, 2, 4)
		items[0], items[1] = shape(tags, 2*id, ids), shape(tags, 2*id+1, ids)
		result = &ListExpr{ElemList: items}
	case 28:
		result = (*ParenExpr)(nil)
	case 29:
		result = (*Operation)(nil)
	case 30:
		result = (*IndexExpr)(nil)
	case 31:
		result = (*ListExpr)(nil)
	case 32:
		result = (*BasicLit)(nil)
	case 33:
		result = (*MapType)(nil)
	default:
		panic("invalid expression tag")
	}
	if tag >= 28 {
		id = 1000 + tag
	}
	ids[result] = id
	return result
}

func observeShape(f func() string) (out string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if _, ok := recovered.(runtime.Error); !ok {
				panic(recovered)
			}
			out = "panic"
		}
	}()
	return f()
}

func TestGoLeanSyntaxExprShape(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SYNTAX_EXPR_SHAPE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c struct {
			Tags []int
			Want string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no expression fixtures")
			}
			t.Logf("all four pinned syntax expression queries matched %d fixtures", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		ids := make(map[Expr]int)
		root := shape(c.Tags, 1, ids)
		identity := func(x Expr) int {
			if x == nil {
				return 0
			}
			id, ok := ids[x]
			if !ok {
				t.Fatal("query changed expression identity")
			}
			return id
		}
		unparen := observeShape(func() string { return strconv.Itoa(identity(Unparen(root))) })
		unpack := observeShape(func() string {
			list := UnpackListExpr(root)
			if list == nil {
				return "nil"
			}
			if original, ok := root.(*ListExpr); ok && cap(list) > 0 {
				if &list[:cap(list)][0] != &original.ElemList[:cap(original.ElemList)][0] {
					t.Fatal("unpacked list lost original backing")
				}
			}
			elements := make([]string, len(list))
			for j, x := range list {
				elements[j] = strconv.Itoa(identity(x))
			}
			return fmt.Sprintf("%d:%s", cap(list), strings.Join(elements, ","))
		})
		typeElem := observeShape(func() string { return strconv.FormatBool(isTypeElem(root)) })
		value := observeShape(func() string { return strconv.FormatBool(isValue(root)) })
		if got := strings.Join([]string{unparen, unpack, typeElem, value}, "|"); got != c.Want {
			t.Fatalf("row %d tags %v: Go = %q, Lean = %q", i, c.Tags, got, c.Want)
		}
	}
}
