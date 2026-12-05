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
	if ring.New(-9) != nil || ring.New(0) != nil {
		log.Fatal("nonpositive sizes must return nil")
	}
	for _, size := range []int{1, 3} {
		head := ring.New(size)
		if head == nil {
			log.Fatalf("New(%d) returned nil", size)
		}
		nodes := []*ring.Ring{head}
		for len(nodes) < size {
			last := nodes[len(nodes)-1]
			next, _ := links(last)
			if next == 0 {
				log.Fatalf("New(%d) left an uninitialized forward link", size)
			}
			nodes = append(nodes, last.Next())
		}
		seen := make(map[*ring.Ring]bool, size)
		for index, node := range nodes {
			if seen[node] || node.Value != nil {
				log.Fatalf("New(%d) did not create %d distinct nil-valued nodes", size, size)
			}
			seen[node] = true
			next, prev := links(node)
			wantNext := reflect.ValueOf(nodes[(index+1)%size]).Pointer()
			wantPrev := reflect.ValueOf(nodes[(index+size-1)%size]).Pointer()
			if next != wantNext || prev != wantPrev {
				log.Fatalf("New(%d) node %d has broken forward or backward links", size, index)
			}
		}
	}
	fmt.Println("New nil, singleton and three-node closure controls passed")
}
