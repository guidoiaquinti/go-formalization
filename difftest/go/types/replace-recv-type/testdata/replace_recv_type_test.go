package types

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesReplaceRecvType(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_REPLACE_RECV_TYPE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	pkg := NewPackage("probe/receiver", "probe")
	named := NewNamed(NewTypeName(1, pkg, "T", nil), NewStruct(nil, nil), nil)
	newer := NewNamed(NewTypeName(2, pkg, "U", nil), NewStruct(nil, nil), nil)
	old, equal := NewPointer(named), NewPointer(named)
	if old == equal || !Identical(old, equal) {
		t.Fatal("wanted separately allocated identical pointer types")
	}
	method := func(name string, receiver Type, variadic bool) *Func {
		var recv *Var
		if receiver != nil {
			recv = NewVar(3, pkg, "recv", receiver)
		}
		var param Type = Typ[Int]
		if variadic {
			param = NewSlice(param)
		}
		sig := NewSignatureType(recv, nil, nil, NewTuple(NewParam(4, pkg, "in", param)),
			NewTuple(NewParam(5, pkg, "out", Typ[String])), variadic)
		fn := NewFunc(6, pkg, name, sig)
		fn.nointerface = true
		return fn
	}
	root := method("root", old, false)
	matched := method("matched", old, true)
	identical := method("identical", equal, false)
	distinct := method("distinct", named, false)
	noReceiver := method("none", nil, false)
	derived := *method("derived", old, false)
	derived.origin = root
	derived.Signature().recv.origin = root.Signature().recv

	ids := map[any]int{}
	id := func(v any) int {
		if num, ok := ids[v]; ok {
			return num
		}
		num := 2*len(ids) + 2
		ids[v] = num
		return num
	}
	originText := func(origin int) string {
		if origin < 0 {
			return "-"
		}
		return strconv.Itoa(origin)
	}
	add := func(input []*Func, from, to Type) {
		t.Helper()
		original := slices.Clone(input)
		beforeFun := make([]Func, len(input))
		beforeSig := make([]Signature, len(input))
		beforeRecv := make([]Var, len(input))
		for j, m := range input {
			beforeFun[j] = *m
			beforeSig[j] = *m.Signature()
			if r := m.Signature().recv; r != nil {
				beforeRecv[j] = *r
			}
		}
		got, copied := replaceRecvType(input, from, to)
		if !slices.Equal(input, original) || len(got) != len(input) ||
			(input == nil) != (got == nil) {
			t.Fatal("input slice changed or output shape mismatch")
		}
		seenFun := map[*Func]bool{}
		seenSig := map[*Signature]bool{}
		seenRecv := map[*Var]bool{}
		expectedCopied := false
		fmt.Fprintf(rows, "%d %d", id(from), id(to))
		rendered := make([]string, len(input))
		for j, m := range input {
			sig := m.Signature()
			recv := sig.recv
			if *m != beforeFun[j] || *sig != beforeSig[j] || recv != nil && *recv != beforeRecv[j] {
				t.Fatalf("input method %d mutated", j)
			}
			funcID, sigID, shape := id(m), id(sig), id(sig.params)
			recvID, recvType := -1, 0
			origFunc, origRecv := -1, -1
			if m.origin != nil {
				origFunc = id(m.origin)
			}
			if recv != nil {
				recvID, recvType = id(recv), id(recv.typ)
				if recv.origin != nil {
					origRecv = id(recv.origin)
				}
			}
			fmt.Fprintf(rows, " %d %d %d %d %d %d %d", funcID, origFunc, sigID, shape, recvID, origRecv, recvType)
			actual := got[j]
			receiverRow := "-,-,-"
			if recv != nil {
				receiverRow = fmt.Sprintf("%d,%s,%d", recvID, originText(origRecv), recvType)
			}
			if recv == nil || recv.typ != from {
				if actual != m {
					t.Fatalf("unmatched method %d not reused", j)
				}
			} else {
				expectedCopied = true
				freshSig := actual.Signature()
				freshRecv := freshSig.recv
				if slices.Contains(original, actual) || freshSig == sig || freshRecv == recv || freshRecv == nil ||
					seenFun[actual] || seenSig[freshSig] || seenRecv[freshRecv] {
					t.Fatalf("method %d did not allocate independent function, receiver, and signature", j)
				}
				seenFun[actual], seenSig[freshSig], seenRecv[freshRecv] = true, true, true
				wantMethod, wantSig, wantRecv := beforeFun[j], beforeSig[j], beforeRecv[j]
				wantMethod.typ = freshSig
				if wantMethod.origin == nil {
					wantMethod.origin = m
				}
				wantSig.recv = freshRecv
				wantRecv.typ = to
				if wantRecv.origin == nil {
					wantRecv.origin = recv
				}
				if *freshSig != wantSig || *actual != wantMethod || *freshRecv != wantRecv {
					t.Fatalf("method %d rewrote non-receiver signature or origin metadata", j)
				}
				funcID++
				sigID++
				origFunc = id(actual.origin)
				receiverRow = fmt.Sprintf("%d,%s,%d", recvID+1, originText(id(freshRecv.origin)), id(freshRecv.typ))
			}
			rendered[j] = fmt.Sprintf("%d,%s,%d,%d,%s", funcID, originText(origFunc), sigID, shape, receiverRow)
		}
		if copied != expectedCopied || len(input) > 0 && (&input[0] == &got[0]) == copied {
			t.Fatal("wrong slice backing identity or copied indicator")
		}
		if copied {
			got[0] = nil
			if !slices.Equal(input, original) {
				t.Fatal("write to output changed input")
			}
		}
		fmt.Fprintf(rows, "|%s:%s\n", strconv.FormatBool(copied), strings.Join(rendered, ";"))
	}
	add(nil, old, newer)
	add(make([]*Func, 0, 2), old, newer)
	for length := 1; length <= 4; length++ {
		for mask := range 1 << length {
			input := make([]*Func, length)
			for j := range input {
				input[j] = []*Func{identical, noReceiver, distinct}[j%3]
				if mask&(1<<j) != 0 {
					input[j] = []*Func{matched, &derived}[j%2]
				}
			}
			for _, pair := range [][2]Type{{old, newer}, {old, old}, {equal, old}, {named, newer}} {
				add(input, pair[0], pair[1])
			}
		}
	}
	add([]*Func{matched, matched, matched}, old, newer)
	add([]*Func{&derived, matched, identical, &derived, noReceiver}, old, equal)
	add([]*Func{noReceiver, distinct}, nil, newer)
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
