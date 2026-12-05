package main

import (
	"container/ring"
	"fmt"
	"log"
	"reflect"
)

func links(r *ring.Ring) [2]uintptr {
	v := reflect.ValueOf(r).Elem()
	return [2]uintptr{v.FieldByName("next").Pointer(), v.FieldByName("prev").Pointer()}
}

func main() {
	var absent *ring.Ring
	if absent.Len() != 0 {
		log.Fatal("nil receiver must have length zero")
	}

	fresh := &ring.Ring{Value: "retained"}
	if links(fresh) != [2]uintptr{} {
		log.Fatal("fixture must start without links")
	}
	length := fresh.Len()
	address := reflect.ValueOf(fresh).Pointer()
	if length != 1 || links(fresh) != [2]uintptr{address, address} || fresh.Value != "retained" {
		log.Fatal("Len must count the fresh node and initialize both links while preserving Value")
	}

	root := ring.New(2)
	root.Link(ring.New(3))
	cursor := root.Prev()
	before := links(cursor)
	cursor.Value = 42
	if cursor.Len() != 5 || links(cursor) != before || cursor.Value != 42 {
		log.Fatal("Len must count the combined ring from a non-root node without rewriting it")
	}
	fmt.Println("nil, fresh node initialization, and linked-ring length controls passed")
}
