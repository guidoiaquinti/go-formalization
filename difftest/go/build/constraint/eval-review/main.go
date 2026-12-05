package main

import (
	"fmt"
	"go/build/constraint"
	"log"
	"runtime"
	"slices"
)

type observation struct {
	result bool
	raised any
	tags   []string
}

func observe(eval func(func(string) bool) bool, outcomes []bool, panicAt int, marker any) (got observation) {
	defer func() { got.raised = recover() }()
	got.result = eval(func(tag string) bool {
		index := len(got.tags)
		got.tags = append(got.tags, tag)
		if index == panicAt {
			panic(marker)
		}
		return outcomes[index]
	})
	return got
}

func check(got observation, result bool, raised any, tags ...string) bool {
	return got.result == result && got.raised == raised && slices.Equal(got.tags, tags)
}

func main() {
	tag := &constraint.TagExpr{Tag: "\x00\xff"}
	left := &constraint.TagExpr{Tag: "left"}
	negation := &constraint.NotExpr{X: tag}
	and := &constraint.AndExpr{X: left, Y: tag}
	or := &constraint.OrExpr{X: left, Y: tag}
	marker := new(int)
	for _, test := range []struct {
		name      string
		eval      func(func(string) bool) bool
		outcomes  []bool
		panicAt   int
		want      bool
		wantPanic any
		tags      []string
	}{
		{"tag bytes", tag.Eval, []bool{true}, -1, true, nil, []string{tag.Tag}},
		{"tag panic", tag.Eval, nil, 0, false, marker, []string{tag.Tag}},
		{"not false", negation.Eval, []bool{false}, -1, true, nil, []string{tag.Tag}},
		{"not panic", negation.Eval, nil, 0, false, marker, []string{tag.Tag}},
		{"and false", and.Eval, []bool{false, true}, -1, false, nil, []string{left.Tag, tag.Tag}},
		{"and right panic", and.Eval, []bool{false}, 1, false, marker, []string{left.Tag, tag.Tag}},
		{"and left panic", and.Eval, nil, 0, false, marker, []string{left.Tag}},
		{"or true", or.Eval, []bool{true, false}, -1, true, nil, []string{left.Tag, tag.Tag}},
		{"or right panic", or.Eval, []bool{true}, 1, false, marker, []string{left.Tag, tag.Tag}},
		{"or left panic", or.Eval, nil, 0, false, marker, []string{left.Tag}},
	} {
		got := observe(test.eval, test.outcomes, test.panicAt, marker)
		if !check(got, test.want, test.wantPanic, test.tags...) {
			log.Fatalf("%s: unexpected observation %+v", test.name, got)
		}
	}

	// Repeated tag observations can have different results; the callback is stateful.
	nested := &constraint.NotExpr{X: &constraint.OrExpr{X: tag, Y: tag}}
	if got := observe(nested.Eval, []bool{false, true}, -1, marker); !check(got, false, nil, tag.Tag, tag.Tag) {
		log.Fatalf("nested repeated tags: unexpected observation %+v", got)
	}

	var nilTag *constraint.TagExpr
	var nilNot *constraint.NotExpr
	for _, expr := range []constraint.Expr{nilTag, nilNot, &constraint.NotExpr{}} {
		got := observe(expr.Eval, nil, -1, marker)
		if _, ok := got.raised.(runtime.Error); !ok || len(got.tags) != 0 {
			log.Fatalf("%T: expected runtime panic without callback, got %+v", expr, got)
		}
	}

	mutatedTag := func(ok func(string) bool) bool { return ok("replacement") }
	if got := observe(mutatedTag, []bool{true}, -1, marker); check(got, true, nil, tag.Tag) {
		log.Fatal("tag replacement survived the byte forwarding witness")
	}
	if got := observe(tag.Eval, []bool{false}, -1, marker); check(got, true, nil, tag.Tag) {
		log.Fatal("missing negation survived the false child witness")
	}
	shortAnd := func(ok func(string) bool) bool { return left.Eval(ok) && tag.Eval(ok) }
	shortOr := func(ok func(string) bool) bool { return left.Eval(ok) || tag.Eval(ok) }
	if got := observe(shortAnd, []bool{false}, 1, marker); check(got, false, marker, left.Tag, tag.Tag) {
		log.Fatal("short-circuit conjunction survived the right panic witness")
	}
	if got := observe(shortOr, []bool{true}, 1, marker); check(got, false, marker, left.Tag, tag.Tag) {
		log.Fatal("short-circuit disjunction survived the right panic witness")
	}
	fmt.Println("14 native Eval profiles matched and four candidate mutants were rejected")
}
