package errors_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	no = iota
	yes
	panics
)

type tree struct {
	id       int
	nilNode  bool
	matches  bool
	custom   int // 0 absent, 1 false, 2 true, 3 panic
	wrap     int // 0 absent, 1 single, 2 multiple, 3 panic
	children []*tree
}

type sliceError []int

func (sliceError) Error() string { return "slice" }

type interfaceField struct{ value any }

func (interfaceField) Error() string { return "interface field" }

type nilSentinel struct{}

func (*nilSentinel) Error() string { return "typed nil sentinel" }

type probe struct {
	tree   *tree
	target error
	calls  *[]int
}

func (*probe) Error() string { return "probe" }

func (p *probe) customIs(target error) bool {
	*p.calls = append(*p.calls, 2*p.tree.id)
	if !reflect.DeepEqual(target, p.target) {
		panic("custom method got the wrong target")
	}
	if p.tree.custom == 3 {
		panic("fixture Is")
	}
	return p.tree.custom == 2
}

func (p *probe) unwrapCall() {
	*p.calls = append(*p.calls, 2*p.tree.id+1)
	if p.tree.wrap == 3 {
		panic("fixture Unwrap")
	}
}

type customProbe struct{ *probe }

func (p customProbe) Is(target error) bool { return p.customIs(target) }

type singleProbe struct {
	*probe
	child error
}

func (p singleProbe) Unwrap() error { p.unwrapCall(); return p.child }

type customSingle struct{ singleProbe }

func (p customSingle) Is(target error) bool { return p.customIs(target) }

type multiProbe struct {
	*probe
	children []error
}

func (p multiProbe) Unwrap() []error { p.unwrapCall(); return p.children }

type customMulti struct{ multiProbe }

func (p customMulti) Is(target error) bool { return p.customIs(target) }

func native(n *tree, target error, calls *[]int) error {
	if n.nilNode {
		return nil
	}
	if n.matches {
		return target
	}
	p := &probe{n, target, calls}
	switch n.wrap {
	case 1, 3:
		var child error
		if len(n.children) != 0 {
			child = native(n.children[0], target, calls)
		}
		single := singleProbe{p, child}
		if n.custom != 0 {
			return &customSingle{single}
		}
		return &single
	case 2:
		children := make([]error, len(n.children))
		for i, child := range n.children {
			children[i] = native(child, target, calls)
		}
		multi := multiProbe{p, children}
		if n.custom != 0 {
			return &customMulti{multi}
		}
		return &multi
	default:
		if n.custom != 0 {
			return &customProbe{p}
		}
		return p
	}
}

func equality(n *tree, targetMode int) int {
	if n.nilNode && targetMode == 0 {
		return yes
	}
	if n.matches {
		if targetMode == 2 || targetMode == 3 {
			return panics
		}
		return yes
	}
	return no
}

func preorder(root *tree) []*tree {
	nodes := []*tree{root}
	for _, child := range root.children {
		if root.wrap == 2 || (root.wrap == 1 && !child.nilNode) {
			nodes = append(nodes, preorder(child)...)
		}
	}
	return nodes
}

// Specification visits pre-order, selecting the first terminating event.
func specification(root *tree, targetMode int, comparable, public bool) (int, []int) {
	if public && (root.nilNode || targetMode == 0) {
		if root.nilNode && targetMode == 0 {
			return yes, nil
		}
		return no, nil
	}
	var calls []int
	for _, n := range preorder(root) {
		if comparable && equality(n, targetMode) != no {
			return equality(n, targetMode), calls
		}
		if n.custom != 0 {
			calls = append(calls, 2*n.id)
			if n.custom != 1 {
				return n.custom - 1, calls
			}
		}
		if n.wrap != 0 {
			calls = append(calls, 2*n.id+1)
			if n.wrap == 3 {
				return panics, calls
			}
		}
	}
	return no, calls
}

func encode(dst *strings.Builder, n *tree, targetMode int, next *int) {
	n.id = *next
	*next = *next + 1
	fmt.Fprintf(dst, " %d %d %d %d %d %d", n.id, bit(n.nilNode), equality(n, targetMode), n.custom, n.wrap, len(n.children))
	for _, child := range n.children {
		encode(dst, child, targetMode, next)
	}
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func capture(f func() bool) (result int) {
	defer func() {
		if recover() != nil {
			result = panics
		}
	}()
	return bit(f())
}

func randomTree(r *rand.Rand, depth, mode int) *tree {
	switch r.IntN(10) {
	case 0:
		return &tree{nilNode: true}
	case 1:
		if mode != 0 {
			return &tree{matches: true}
		}
	}
	result := &tree{custom: r.IntN(4)}
	if depth == 0 {
		return result
	}
	result.wrap = r.IntN(4)
	switch result.wrap {
	case 1:
		result.children = []*tree{randomTree(r, depth-1, mode)}
	case 2:
		for range r.IntN(4) {
			result.children = append(result.children, randomTree(r, depth-1, mode))
		}
	}
	return result
}

func TestGoLeanErrorIs(t *testing.T) {
	targets := []error{nil, errors.New("identity"), sliceError{1, 2}, interfaceField{[]int{3}}, (*nilSentinel)(nil)}
	var rows strings.Builder
	add := func(root *tree, mode int, forceComparable bool) {
		t.Helper()
		for _, public := range []bool{false, true} {
			comparable := forceComparable
			if public {
				comparable = mode != 0 && mode != 2
			}
			var row strings.Builder
			fmt.Fprintf(&row, "%d %d %d", bit(public), bit(mode == 0), bit(comparable))
			index := 0
			encode(&row, root, mode, &index)
			var calls []int
			var target error
			if mode == 5 {
				target = &customProbe{&probe{tree: root, calls: &calls}}
				target.(*customProbe).target = target
			} else {
				target = targets[mode]
			}
			err := native(root, target, &calls)
			result := capture(func() bool {
				if public {
					return errors.Is(err, target)
				}
				return errors.IsInternalForGoLean(err, target, comparable)
			})
			want, trace := specification(root, mode, comparable, public)
			if result != want || !slices.Equal(calls, trace) {
				t.Fatalf("row %s: got (%d, %v), want (%d, %v)", &row, result, calls, want, trace)
			}
			fmt.Fprintf(&rows, "%s|%d", &row, want)
			for _, call := range trace {
				fmt.Fprintf(&rows, " %d", call)
			}
			rows.WriteByte('\n')
		}
	}
	add(&tree{nilNode: true}, 0, true)
	add(&tree{nilNode: true}, 1, true)
	add(&tree{custom: 3}, 0, true)
	add(&tree{matches: true}, 1, true)
	add(&tree{matches: true}, 1, false)
	add(&tree{matches: true}, 2, true)
	add(&tree{matches: true}, 3, true)
	add(&tree{custom: 2, wrap: 3}, 2, false)
	add(&tree{custom: 3, wrap: 3}, 2, false)
	add(&tree{wrap: 1, children: []*tree{{nilNode: true}}}, 0, true)
	add(&tree{wrap: 2, children: []*tree{{nilNode: true}, {custom: 3}}}, 0, true)
	add(&tree{wrap: 2, children: []*tree{{wrap: 1, children: []*tree{{custom: 2}}}, {custom: 3}}}, 1, true)
	add(&tree{wrap: 2, children: []*tree{{wrap: 1, children: []*tree{{nilNode: true}}}, {custom: 2}}}, 1, true)
	add(&tree{wrap: 2}, 1, true)
	add(&tree{matches: true}, 4, true)
	add(&tree{matches: true, custom: 3}, 5, false)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			mode := random.IntN(len(targets))
			add(randomTree(random, 4, mode), mode, random.IntN(2) == 1)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ERRORS_IS_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
