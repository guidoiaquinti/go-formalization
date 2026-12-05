package main

import (
	"fmt"
	"go/doc"
	"go/doc/comment"
	"log"
	"reflect"
)

func main() {
	for _, pkg := range []*doc.Package{nil, {Name: "example", ImportPath: "example.org/doc", Doc: "Package example."}} {
		first, second := pkg.Printer(), pkg.Printer()
		if first == nil || second == nil || first == second ||
			!reflect.ValueOf(*first).IsZero() || !reflect.ValueOf(*second).IsZero() {
			log.Fatal("Printer did not return distinct zero configurations")
		}
		first.HeadingLevel = 5
		first.TextCodePrefix = "::"
		first.HeadingID = func(*comment.Heading) string { return "heading" }
		third := pkg.Printer()
		if third == nil || third == first || third == second ||
			!reflect.ValueOf(*second).IsZero() || !reflect.ValueOf(*third).IsZero() {
			log.Fatal("Printer returned shared configuration after customization")
		}
	}
	fmt.Println("Printer controls passed for nil and populated packages, zero configuration and fresh allocation")
}
