package main

import (
	"container/ring"
	"fmt"
	"log"
)

func main() {
	root := ring.New(4)
	first, second, last := root.Next(), root.Move(2), root.Prev()
	if got := root.Unlink(0); got != nil || root.Next() != first || root.Prev() != last {
		log.Fatal("Unlink zero must return nil and leave the ring unchanged")
	}
	if got := root.Unlink(8); got != first || root.Next() != first ||
		root.Prev() != last || first.Prev() != root || first.Next() != second {
		log.Fatal("Positive multiple of the length must preserve the ring and return the old successor")
	}
	if got := root.Unlink(6); got != first || root.Next() != last || root.Prev() != last ||
		last.Next() != root || last.Prev() != root || first.Next() != second ||
		first.Prev() != second || second.Next() != first || second.Prev() != first {
		log.Fatal("Unlink six on a four-node ring must detach the first two nodes and close both cycles")
	}
	fmt.Println("Unlink controls passed for zero, positive multiple, and nonzero remainder")
}
