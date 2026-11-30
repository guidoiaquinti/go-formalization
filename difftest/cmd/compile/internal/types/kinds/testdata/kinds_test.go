package types

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanCompilerTypeKinds(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_TYPE_KINDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	kinds := []Kind{Txxx, TINT8, TUINT8, TINT16, TUINT16, TINT32, TUINT32, TINT64, TUINT64, TINT, TUINT, TUINTPTR,
		TCOMPLEX64, TCOMPLEX128, TFLOAT32, TFLOAT64, TBOOL, TPTR, TFUNC, TSLICE, TARRAY, TSTRUCT, TCHAN,
		TMAP, TINTER, TFORW, TANY, TSTRING, TUNSAFEPTR, TIDEAL, TNIL, TBLANK, TFUNCARGS, TCHANARGS, TSSA, TTUPLE, TRESULTS}
	if len(kinds) != int(NTYPE) {
		t.Fatal("stored compiler kind domain changed")
	}
	representatives := make([]Type, len(kinds))
	for i, k := range kinds {
		representatives[i].kind = k
	}
	singletons := []*Type{nil, UntypedInt, UntypedRune, UntypedFloat, UntypedComplex}
	for row := 0; ; row++ {
		var c struct {
			Kind, Identity, Wanted, Dir int
			Want                        string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned kind and direction rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		var ty *Type
		switch {
		case c.Identity != 0:
			ty = singletons[c.Identity]
		case c.Kind >= 0:
			ty = &representatives[c.Kind]
		}
		list := []string{strconv.FormatBool(ty.IsKind(Kind(c.Wanted)))}
		if ty == nil {
			for range 9 {
				list = append(list, "-")
			}
		} else {
			list = append(list, fmt.Sprint(uint8(ty.Kind())))
			for _, v := range []bool{ty.IsBoolean(), ty.IsInteger(), ty.IsSigned(), ty.IsUnsigned(), ty.IsFloat(),
				ty.IsComplex(), ty.IsScalar(), ty.IsUintptr()} {
				list = append(list, strconv.FormatBool(v))
			}
		}
		dir := ChanDir(c.Dir)
		list = append(list, strconv.FormatBool(dir.CanRecv()), strconv.FormatBool(dir.CanSend()))
		if got := strings.Join(list, "|"); got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
