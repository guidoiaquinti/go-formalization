package main

import (
	"log"
	"runtime"
	"slices"
	"text/template/parse"
)

func add(c *parse.ChainNode, field string) (failure any) {
	defer func() { failure = recover() }()
	c.Add(field)
	return nil
}

func main() {
	for _, tc := range []struct{ field, want string }{
		{"", "no dot in field"},
		{"plain", "no dot in field"},
		{".", "empty field"},
	} {
		if got := add(nil, tc.field); got != tc.want {
			log.Fatalf("Add(nil, %q) panicked with %v, want %q", tc.field, got, tc.want)
		}
	}
	if got := add(nil, ".ok"); got == nil {
		log.Fatal("Add(nil, valid field) returned")
	} else if _, ok := got.(runtime.Error); !ok {
		log.Fatalf("Add(nil, valid field) panic = %v, want runtime error", got)
	}

	node := parse.NewIdentifier("base")
	c := &parse.ChainNode{
		NodeType: parse.NodeChain,
		Pos:      12,
		Node:     node,
		Field:    []string{"prior", "last"},
	}
	for _, field := range []string{".a.b", "..\xff\x00"} {
		if failure := add(c, field); failure != nil {
			log.Fatalf("Add(%q) panicked: %v", field, failure)
		}
	}
	want := []string{"prior", "last", "a.b", ".\xff\x00"}
	if got := add(c, "."); got != "empty field" {
		log.Fatalf("Add(lone dot) panicked with %v, want empty field", got)
	}
	if c.NodeType != parse.NodeChain || c.Pos != 12 || c.Node != node || !slices.Equal(c.Field, want) {
		log.Fatalf("chain changed incorrectly: type %v, pos %v, node %p, fields %q", c.NodeType, c.Pos, c.Node, c.Field)
	}
}
