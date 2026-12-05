package main

import (
	"flag"
	"fmt"
	"go/token"
	"go/types"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var (
	integer = types.Typ[types.Int]
	text    = types.Typ[types.String]
	bytes   = types.NewSlice(types.Typ[types.Byte])
	ints    = types.NewSlice(integer)
)

func variable(name string, typ types.Type) *types.Var {
	return types.NewVar(token.NoPos, nil, name, typ)
}

func parameter(terms ...types.Type) *types.TypeParam {
	var embedded []types.Type
	if len(terms) > 0 {
		union := make([]*types.Term, len(terms))
		for i, t := range terms {
			union[i] = types.NewTerm(true, t)
		}
		embedded = append(embedded, types.NewUnion(union))
	}
	constraint := types.NewInterfaceType(nil, embedded).Complete()
	return types.NewTypeParam(types.NewTypeName(token.NoPos, nil, "T", nil), constraint)
}

func outcome(constructor func() *types.Signature) (sig *types.Signature, panicText string) {
	defer func() {
		if p := recover(); p != nil {
			panicText = fmt.Sprint(p)
		}
	}()
	return constructor(), ""
}

func contract() bool {
	matched := true
	for _, c := range []struct {
		name string
		last *types.TypeParam
	}{
		{"~int | ~[]byte", parameter(integer, bytes)},
		{"~[]byte | ~int", parameter(bytes, integer)},
	} {
		params := types.NewTuple(variable("x", c.last))
		for _, api := range []struct {
			name string
			call func() *types.Signature
		}{
			{"NewSignature", func() *types.Signature { return types.NewSignature(nil, params, nil, true) }},
			{"NewSignatureType", func() *types.Signature { return types.NewSignatureType(nil, nil, nil, params, nil, true) }},
		} {
			sig, p := outcome(api.call)
			if p == "" {
				fmt.Printf("%s, %s: got %s, expected rejection\n", api.name, c.name, sig)
				matched = false
			} else {
				fmt.Printf("%s, %s: rejected with %q\n", api.name, c.name, p)
			}
		}
	}
	return matched
}

type bindingCase struct {
	rparams, tparams []int
	indices          [2]int
	panicText        string
}

var bindings = []bindingCase{
	{indices: [2]int{-1, -1}},
	{rparams: []int{0, 1}, indices: [2]int{0, 1}},
	{tparams: []int{1, 0}, indices: [2]int{1, 0}},
	{rparams: []int{0}, tparams: []int{1}, indices: [2]int{0, 0}},
	{rparams: []int{0, 0}, tparams: []int{1}, indices: [2]int{0, -1}, panicText: "type parameter bound more than once"},
	{rparams: []int{0}, tparams: []int{1, 0}, indices: [2]int{0, 0}, panicText: "type parameter bound more than once"},
}

func checkBinding(recv *types.Var, params, results *types.Tuple, variadic bool,
	variadicOutcome, variadicPanic, row string, profile bindingCase) string {
	slots := [2]*types.TypeParam{parameter(), parameter()}
	collect := func(ids []int) []*types.TypeParam {
		var selected []*types.TypeParam
		for _, id := range ids {
			selected = append(selected, slots[id])
		}
		return selected
	}
	receiverTypes, formalTypes := collect(profile.rparams), collect(profile.tparams)
	outcomeTag, wantPanic, wantIndices := "ok", profile.panicText, profile.indices
	switch {
	case variadicPanic != "":
		outcomeTag, wantPanic, wantIndices = variadicOutcome, variadicPanic, [2]int{-1, -1}
	case len(receiverTypes) != 0 && recv == nil:
		outcomeTag, wantPanic, wantIndices = "receiver", "function with receiver type parameters must have a receiver", [2]int{-1, -1}
	case wantPanic != "":
		outcomeTag = "rebind"
	}
	got, panicText := outcome(func() *types.Signature {
		return types.NewSignatureType(recv, receiverTypes, formalTypes, params, results, variadic)
	})
	indices := [2]int{slots[0].Index(), slots[1].Index()}
	if panicText != wantPanic || indices != wantIndices {
		log.Fatalf("profile [%s]: got panic %q, indices %v; want %q, %v", row, panicText, indices, wantPanic, wantIndices)
	}
	wire := fmt.Sprintf("%s %d %d", outcomeTag, wantIndices[0], wantIndices[1])
	if wantPanic != "" {
		return wire
	}
	equalList := func(got *types.TypeParamList, want []*types.TypeParam) bool {
		if got.Len() != len(want) || (got == nil) != (len(want) == 0) {
			return false
		}
		for i, typ := range want {
			if got.At(i) != typ {
				return false
			}
		}
		return true
	}
	if got == nil || got.Recv() != recv || got.Params() != params || got.Results() != results ||
		got.Variadic() != variadic || !equalList(got.RecvTypeParams(), receiverTypes) ||
		!equalList(got.TypeParams(), formalTypes) {
		log.Fatalf("profile [%s]: signature metadata disagrees", row)
	}
	recvTag, resultTag := 0, 0
	if recv != nil {
		recvTag = 1
	}
	if results != nil {
		resultTag = 1
	}
	ids := func(values []int) string {
		var parts []string
		for _, value := range values {
			parts = append(parts, fmt.Sprint(value))
		}
		return "[" + strings.Join(parts, ",") + "]"
	}
	return fmt.Sprintf("%s %d %t %d %t %d %d %s %s", wire, recvTag, params != nil, resultTag, variadic,
		len(receiverTypes), len(formalTypes), ids(profile.rparams), ids(profile.tparams))
}

func main() {
	contractMode := flag.Bool("contract", false, "check the documented variadic restriction without Lean")
	flag.Parse()
	if *contractMode {
		if !contract() {
			log.Fatal("variadic type parameter accepted without a common slice type")
		}
		return
	}
	named := types.NewNamed(types.NewTypeName(token.NoPos, nil, "Named", nil), bytes, nil)
	lastTypes := []types.Type{nil, integer, bytes, text, named, parameter(integer, bytes),
		parameter(bytes, integer), parameter(text, bytes), parameter(ints, bytes), parameter()}
	var input strings.Builder
	var rows, expected []string
	for tag, last := range lastTypes {
		for recvTag := range 2 {
			for resultTag := range 2 {
				for variadic := range 2 {
					var recv *types.Var
					var params, results *types.Tuple
					if recvTag != 0 {
						recv = variable("r", integer)
					}
					if last != nil {
						params = types.NewTuple(variable("x", last))
					}
					if resultTag != 0 {
						results = types.NewTuple(variable("out", text))
					}
					isVariadic := variadic == 1
					row := fmt.Sprintf("%d %d %d %d", tag, recvTag, resultTag, variadic)
					want := fmt.Sprintf("%d %t %d %t true true", recvTag, params != nil, resultTag, isVariadic)
					wantPanic := ""
					if isVariadic {
						switch tag {
						case 0:
							want, wantPanic = "missing", "variadic function must have at least one parameter"
						case 1, 6, 8, 9:
							want, wantPanic = "invalid", "got "+last.String()+", want variadic parameter of slice or string type"
						}
					}
					got, panicText := outcome(func() *types.Signature {
						return types.NewSignature(recv, params, results, isVariadic)
					})
					if panicText != wantPanic {
						log.Fatalf("profile [%s]: got panic %q, want %q", row, panicText, wantPanic)
					}
					if wantPanic == "" && (got == nil || got.Recv() != recv || got.Params() != params ||
						got.Results() != results || got.Variadic() != isVariadic ||
						got.TypeParams() != nil || got.RecvTypeParams() != nil) {
						log.Fatalf("profile [%s]: signature metadata disagrees", row)
					}
					appendCase := func(profile int, want string) {
						wire := fmt.Sprintf("%s %d", row, profile)
						fmt.Fprintln(&input, wire)
						rows = append(rows, wire)
						expected = append(expected, want)
					}
					appendCase(-1, want)
					for i, binding := range bindings {
						profile := fmt.Sprintf("%s %d", row, i)
						appendCase(i, checkBinding(recv, params, results, isVariadic, want, wantPanic, profile, binding))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-new-signature", len(rows), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, expected[i])
		}
	}
	fmt.Printf("%d NewSignature and %d NewSignatureType profiles agreed in Go and Lean\n", len(rows)/(len(bindings)+1), len(rows)*len(bindings)/(len(bindings)+1))
}
