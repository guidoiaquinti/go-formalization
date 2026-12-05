package main

import (
	"container/ring"
	"fmt"
	"log"
)

func main() {
	root := ring.New(3)
	next, last := root.Next(), root.Prev()
	if got := root.Link(next); got != next || root.Next() != next ||
		next.Prev() != root || next.Next() != last || last.Next() != root {
		log.Fatal("Link to the immediate successor must preserve links and return that successor")
	}
	if got := root.Link(root); got != next || root.Next() != root || root.Prev() != root ||
		next.Next() != last || next.Prev() != last || last.Next() != next || last.Prev() != next {
		log.Fatal("Link to the receiver must isolate it and return the closed remaining ring")
	}

	other := &ring.Ring{Value: 17}
	if got := root.Link(other); got != root || root.Next() != other || root.Prev() != other ||
		other.Next() != root || other.Prev() != root || other.Value != 17 {
		log.Fatal("Link must initialize the fresh argument and splice both directions")
	}
	fmt.Println("Link controls passed for aliased, self-splitting, and lazy-argument cases")
}
