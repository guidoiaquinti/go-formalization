package errors_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

const (
	publicAs = iota
	privateAs
	publicAsType
	privateAsType
)

const (
	no = iota
	yes
	panics
	badNil
	badPointer
	badElement
)

const (
	absent = iota
	falseKeep
	falseWrite
	trueKeep
	trueWrite
	panicWrite
)

const (
	noUnwrap = iota
	oneChild
	manyChildren
	panicUnwrap
)

type tree struct {
	id       int
	missing  bool
	match    int // 0 mismatch, 1 concrete match, 2 typed nil match
	custom   int
	wrap     int
	children []*tree
}

type matched struct{ token int }

func (*matched) Error() string { return "match" }
func (*matched) mark()         {}
func (*matched) As(any) bool   { panic("incorrectly delegated a direct match") }
func (*matched) Unwrap() error { panic("incorrectly unwrapped a direct match") }

type trace struct {
	calls   []int
	target  **matched
	badCell bool
}

type probe struct {
	node  *tree
	trace *trace
}

func (*probe) Error() string { return "probe" }

func (p *probe) customAs(target any) bool {
	state := p.trace
	state.calls = append(state.calls, 2*p.node.id)
	cell, ok := target.(**matched)
	if !ok || cell == nil || (state.target != nil && state.target != cell) {
		state.badCell = true
		panic("wrong target cell")
	}
	state.target = cell
	switch p.node.custom {
	case falseWrite, trueWrite, panicWrite:
		*cell = &matched{p.node.id + 1024}
	}
	if p.node.custom == panicWrite {
		panic("fixture As")
	}
	return p.node.custom == trueKeep || p.node.custom == trueWrite
}

func (p *probe) unwrapCall() {
	p.trace.calls = append(p.trace.calls, 2*p.node.id+1)
	if p.node.wrap == panicUnwrap {
		panic("fixture Unwrap")
	}
}

type customProbe struct{ *probe }

func (p customProbe) As(target any) bool { return p.customAs(target) }

type singleProbe struct {
	*probe
	child error
}

func (p singleProbe) Unwrap() error { p.unwrapCall(); return p.child }

type customSingle struct{ singleProbe }

func (p customSingle) As(target any) bool { return p.customAs(target) }

type multiProbe struct {
	*probe
	children []error
}

func (p multiProbe) Unwrap() []error { p.unwrapCall(); return p.children }

type customMulti struct{ multiProbe }

func (p customMulti) As(target any) bool { return p.customAs(target) }

func native(n *tree, calls *trace) error {
	if n.missing {
		return nil
	}
	switch n.match {
	case 1:
		return &matched{n.id + 2}
	case 2:
		return (*matched)(nil)
	}
	p := &probe{n, calls}
	switch n.wrap {
	case oneChild, panicUnwrap:
		var child error
		if len(n.children) != 0 {
			child = native(n.children[0], calls)
		}
		single := singleProbe{p, child}
		if n.custom != absent {
			return &customSingle{single}
		}
		return &single
	case manyChildren:
		children := make([]error, len(n.children))
		for i, child := range n.children {
			children[i] = native(child, calls)
		}
		multi := multiProbe{p, children}
		if n.custom != absent {
			return &customMulti{multi}
		}
		return &multi
	default:
		if n.custom != absent {
			return &customProbe{p}
		}
		return p
	}
}

func valueToken(e *matched) int {
	if e == nil {
		return 1
	}
	return e.token
}

func slotToken(slot **matched) int {
	if slot == nil {
		return 0
	}
	return valueToken(*slot)
}

func directToken(n *tree) int {
	switch n.match {
	case 1:
		return n.id + 2
	case 2:
		return 1
	default:
		return 0
	}
}

type result struct {
	code, value, slot int
	calls             []int
}

func (r result) String() string {
	var row strings.Builder
	fmt.Fprintf(&row, "%d %d %d", r.code, r.value, r.slot)
	for _, call := range r.calls {
		fmt.Fprintf(&row, " %d", call)
	}
	return row.String()
}

// The oracle evaluates the first successful or panicking event in preorder.
// A delegate's write is observable even when its boolean result is false.
func preorder(root *tree) []*tree {
	ordered := []*tree{root}
	for _, child := range root.children {
		if !child.missing {
			ordered = append(ordered, preorder(child)...)
		}
	}
	return ordered
}

func specification(root *tree, mode, shape, initial int) result {
	out := result{slot: initial}
	switch {
	case root.missing:
		if mode == privateAs {
			out.code = panics
		}
		return out
	case mode == publicAs && shape != 0:
		out.code = shape + 2
		return out
	}
	for _, n := range preorder(root) {
		if got := directToken(n); got != 0 {
			out.code = yes
			if mode >= publicAsType {
				out.value = got
			} else {
				out.slot = got
			}
			return out
		}
		if n.custom != absent {
			out.calls = append(out.calls, 2*n.id)
			if out.slot == 0 {
				out.slot = 1
			}
			if n.custom == falseWrite || n.custom == trueWrite || n.custom == panicWrite {
				out.slot = n.id + 1024
			}
			switch n.custom {
			case trueKeep, trueWrite:
				out.code = yes
				if mode >= publicAsType {
					out.value = out.slot
				}
				return out
			case panicWrite:
				out.code = panics
				return out
			}
		}
		if n.wrap != noUnwrap {
			out.calls = append(out.calls, 2*n.id+1)
			if n.wrap == panicUnwrap {
				out.code = panics
				return out
			}
		}
	}
	return out
}

func encode(dst *strings.Builder, n *tree, next *int) {
	n.id = *next
	*next = *next + 1
	present := 1
	if n.missing {
		present = 0
	}
	fmt.Fprintf(dst, " %d %d %d %d %d %d", n.id, present, directToken(n), n.custom, n.wrap, len(n.children))
	for _, child := range n.children {
		encode(dst, child, next)
	}
}

func runNative(root *tree, mode, shape, initial int) (out result, invalidCell bool) {
	var state trace
	err := native(root, &state)
	var cell **matched
	if initial != 0 {
		cell = new(*matched)
		if initial > 1 {
			*cell = &matched{initial}
		}
	}
	if mode < publicAsType {
		state.target = cell
	}
	defer func() {
		if caught := recover(); caught != nil {
			out.code, out.value = panics, 0
			switch caught {
			case "errors: target cannot be nil":
				out.code = badNil
			case "errors: target must be a non-nil pointer":
				out.code = badPointer
			case "errors: *target must be interface or implement error":
				out.code = badElement
			}
		}
		if mode == publicAsType {
			cell = state.target
		}
		out.slot, out.calls = slotToken(cell), state.calls
		invalidCell = state.badCell || (state.target != nil && state.target != cell)
	}()

	var success bool
	switch mode {
	case publicAs:
		var target any = cell
		switch shape {
		case 1:
			target = nil
		case 2:
			target = (*matched)(nil) // A non-pointer probe also exercises this branch below.
		case 3:
			target = new(int)
		}
		success = errors.As(err, target)
	case privateAs:
		success = errors.AsInternalForGoLean(err, cell)
	case publicAsType:
		var got *matched
		got, success = errors.AsType[*matched](err)
		if success || got != nil {
			out.value = valueToken(got)
		}
	case privateAsType:
		var got *matched
		got, success = errors.AsTypeInternalForGoLean[*matched](err, &cell)
		if success || got != nil {
			out.value = valueToken(got)
		}
	}
	if success {
		out.code = yes
	}
	return out, false
}

func randomTree(r *rand.Rand, depth int) *tree {
	switch r.IntN(10) {
	case 0:
		return &tree{missing: true}
	case 1:
		return &tree{match: 1}
	case 2:
		return &tree{match: 2}
	}
	result := &tree{custom: r.IntN(6)}
	if depth == 0 {
		return result
	}
	result.wrap = r.IntN(4)
	switch result.wrap {
	case oneChild:
		result.children = []*tree{randomTree(r, depth-1)}
	case manyChildren:
		for range r.IntN(4) {
			result.children = append(result.children, randomTree(r, depth-1))
		}
	}
	return result
}

func TestGoLeanErrorAs(t *testing.T) {
	var rows strings.Builder
	add := func(root *tree, shape, prior int) {
		t.Helper()
		for mode := publicAs; mode <= privateAsType; mode++ {
			initial, targetShape := prior, 0
			switch mode {
			case publicAs:
				targetShape = shape
			case publicAsType:
				initial = 0
			case privateAsType:
				if prior == 1 {
					initial = 0
				}
			}
			var row strings.Builder
			fmt.Fprintf(&row, "%d %d %d", mode, targetShape, initial)
			index := 0
			encode(&row, root, &index)
			want := specification(root, mode, targetShape, initial)
			got, invalidCell := runNative(root, mode, targetShape, initial)
			if invalidCell || got.String() != want.String() {
				t.Fatalf("row %s: Go %q, want %q, invalid target cell %t", row.String(), got, want, invalidCell)
			}
			fmt.Fprintf(&rows, "%s|%s\n", row.String(), want.String())
		}
	}
	for shape := 0; shape < 4; shape++ {
		add(&tree{missing: true}, shape, 900)
		add(&tree{match: 1}, shape, 900)
	}
	for _, tc := range []*tree{
		{match: 2},
		{custom: falseKeep},
		{custom: falseWrite},
		{custom: trueKeep},
		{custom: trueWrite},
		{custom: panicWrite},
		{wrap: panicUnwrap},
		{wrap: oneChild, children: []*tree{{missing: true}}},
		{wrap: oneChild, children: []*tree{{match: 2}}},
		{wrap: manyChildren, children: []*tree{{missing: true}, {match: 1}, {custom: panicWrite}}},
		{wrap: manyChildren, children: []*tree{{custom: falseWrite}, {custom: trueKeep}, {match: 1}}},
		{custom: falseWrite, wrap: manyChildren, children: []*tree{{wrap: oneChild, children: []*tree{{match: 1}}}, {custom: panicWrite}}},
		{custom: falseWrite, wrap: panicUnwrap},
	} {
		add(tc, 0, 1)
	}

	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			shape := 0
			if rng.IntN(12) == 0 {
				shape = 1 + rng.IntN(3)
			}
			prior := 1
			if rng.IntN(2) == 0 {
				prior = 900
			}
			add(randomTree(rng, 4), shape, prior)
		}
	}

	var destination interface{ mark() }
	marker := &matched{2}
	if !errors.As(marker, &destination) || destination != marker {
		t.Fatal("As must accept a pointer to a non-error interface implemented by the error")
	}
	func() {
		defer func() {
			if got := recover(); got != "errors: target must be a non-nil pointer" {
				t.Errorf("As non-pointer panic = %v", got)
			}
		}()
		errors.As(marker, reflect.ValueOf(marker))
	}()

	if err := os.WriteFile(os.Getenv("GOLEAN_ERRORS_AS_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
