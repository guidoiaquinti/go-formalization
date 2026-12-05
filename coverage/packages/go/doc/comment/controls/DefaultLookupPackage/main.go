package main

import (
	"fmt"
	"go/doc/comment"
	"log"
)

func main() {
	for _, test := range []struct {
		name string
		ok   bool
	}{
		{"bufio", true}, {"math", true}, {"uuid", true}, {"weak", true},
		{"", false}, {"Math", false}, {"math/", false}, {"net/http", false},
		{"weak\x00", false}, {"\xffmath", false}, {"notastdpackage", false},
	} {
		path, ok := comment.DefaultLookupPackage(test.name)
		if ok != test.ok || (ok && path != test.name) || (!ok && path != "") {
			log.Fatalf("DefaultLookupPackage(%q) = (%q, %t), want membership %t", test.name, path, ok, test.ok)
		}
	}
	fmt.Println("DefaultLookupPackage controls passed for exact names, slash paths, case and byte boundaries")
}
