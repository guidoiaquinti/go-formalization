package main

import (
	"container/ring"
	"fmt"
	"log"
	"reflect"
)

func links(r *ring.Ring) (next, prev uintptr) {
	value := reflect.ValueOf(r).Elem()
	return value.FieldByName("next").Pointer(), value.FieldByName("prev").Pointer()
}

func main() {
	a, b, c := ring.New(1), ring.New(1), ring.New(1)
	a.Link(c)
	a.Link(b)
	b.Value = "keep"
	if got := b.Move(-4); got != a {
		log.Fatal("Move(-4) from the second node of a three-node ring must land on the first")
	}
	if got := b.Move(4); got != c {
		log.Fatal("Move(4) from the second node of a three-node ring must land on the third")
	}
	if b.Value != "keep" || b.Prev() != a || b.Next() != c {
		log.Fatal("Move modified the receiver")
	}
	lazy := &ring.Ring{Value: b}
	if got := lazy.Move(0); got != lazy || lazy.Value != b {
		log.Fatal("Move(0) changed a lazy receiver's identity or Value")
	}
	next, prev := links(lazy)
	id := reflect.ValueOf(lazy).Pointer()
	if next != id || prev != id {
		log.Fatal("Move(0) failed to initialize both lazy links")
	}
	fmt.Println("Move signed direction and zero-step lazy initialization controls passed")
}
