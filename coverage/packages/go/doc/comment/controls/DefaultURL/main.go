package main

import (
	"fmt"
	"go/doc/comment"
	"log"
)

func main() {
	cases := []struct {
		base string
		link comment.DocLink
		want string
	}{
		{"", comment.DocLink{}, "#"},
		{"unused/", comment.DocLink{Recv: "T"}, "#T."},
		{"unused", comment.DocLink{Name: "Read"}, "#Read"},
		{"", comment.DocLink{ImportPath: "fmt"}, "/fmt"},
		{"/pkg//", comment.DocLink{ImportPath: "fmt", Recv: "ignored"}, "/pkg//fmt/"},
		{"/pkg", comment.DocLink{ImportPath: "fmt", Name: "Print"}, "/pkg/fmt#Print"},
		{"/pkg/", comment.DocLink{ImportPath: "io", Recv: "T", Name: "Read"}, "/pkg/io/#T.Read"},
		{"base", comment.DocLink{ImportPath: "literal", Name: "\xff"}, "base/literal#\xff"},
	}
	for i, test := range cases {
		if got := test.link.DefaultURL(test.base); got != test.want {
			log.Fatalf("DefaultURL fixture %d: got %q, want %q", i, got, test.want)
		}
	}
	fmt.Printf("%d DefaultURL controls passed for literal bytes and branch precedence\n", len(cases))
}
