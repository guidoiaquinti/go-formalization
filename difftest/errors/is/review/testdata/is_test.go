package errors_test

import (
	"errors"
	"slices"
	"testing"
)

type isReviewNode struct {
	name     string
	trace    *[]string
	match    bool
	children []error
}

func (n *isReviewNode) Error() string { return n.name }
func (n *isReviewNode) Is(error) bool {
	*n.trace = append(*n.trace, "Is/"+n.name)
	return n.match
}
func (n *isReviewNode) Unwrap() []error {
	*n.trace = append(*n.trace, "Unwrap/"+n.name)
	return n.children
}

type isReviewSingle struct {
	child error
}

func (s isReviewSingle) Error() string { return "single" }
func (s isReviewSingle) Unwrap() error { return s.child }

func TestGoLeanErrorsIsReview(t *testing.T) {
	var trace []string
	root := &isReviewNode{name: "root", trace: &trace}
	if errors.Is(root, nil) || len(trace) != 0 {
		t.Fatalf("nil target must bypass methods, observed %v", trace)
	}
	if !errors.Is(root, root) || len(trace) != 0 {
		t.Fatalf("equality must bypass methods, observed %v", trace)
	}
	if errors.GoLeanReviewPrivateIs(root, root, false) || !slices.Equal(trace, []string{"Is/root", "Unwrap/root"}) {
		t.Fatalf("explicit false flag must suppress equality, observed %v", trace)
	}
	if errors.GoLeanReviewPrivateIs(isReviewSingle{}, nil, true) {
		t.Fatal("single unwrap to nil must terminate without matching a nil target")
	}

	trace = nil
	left := &isReviewNode{name: "left", trace: &trace}
	match := &isReviewNode{name: "match", trace: &trace, match: true}
	right := &isReviewNode{name: "right", trace: &trace, match: true}
	left.children = []error{match}
	root.children = []error{left, right}
	want := []string{"Is/root", "Unwrap/root", "Is/left", "Unwrap/left", "Is/match"}
	if !errors.GoLeanReviewPrivateIs(root, errors.New("target"), true) || !slices.Equal(trace, want) {
		t.Fatalf("private search must visit descendants before siblings and stop at match, observed %v", trace)
	}
}
