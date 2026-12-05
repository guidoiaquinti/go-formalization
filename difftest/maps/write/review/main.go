package main

import (
	"fmt"
	"log"
	"maps"
)

type table map[int]int

func expectMap(name string, got, want table) {
	if got == nil || len(got) != len(want) {
		log.Fatalf("%s = %v, want nonnil map %v", name, got, want)
	}
	for key, value := range want {
		if actual, ok := got[key]; !ok || actual != value {
			log.Fatalf("%s[%d] = (%d, %t), want %d", name, key, actual, ok, value)
		}
	}
}

func panicValue(run func()) (value any) {
	defer func() { value = recover() }()
	run()
	return
}

func main() {
	source := table{1: 0, 3: -8}
	destination := table{1: 17, 2: 22}
	maps.Copy(destination, source)
	expectMap("copy destination", destination, table{1: 0, 2: 22, 3: -8})
	expectMap("copy source", source, table{1: 0, 3: -8})
	var nilMap table
	maps.Copy(nilMap, table{})
	if panicValue(func() { maps.Copy(nilMap, source) }) == nil {
		log.Fatal("copy into nil with nonempty source did not panic")
	}

	panicToken := new(int)
	produce := func(yield func(int, int) bool) {
		yield(1, 41)
		yield(3, -9)
		yield(1, 7)
		panic(panicToken)
	}
	destination = table{1: 17, 2: 22}
	if recovered := panicValue(func() { maps.Insert(destination, produce) }); recovered != panicToken {
		log.Fatalf("insert panic = %v, want the producer's panic", recovered)
	}
	expectMap("insert partial destination", destination, table{1: 7, 2: 22, 3: -9})
	yieldReturned := false
	if recovered := panicValue(func() {
		maps.Insert(nilMap, func(yield func(int, int) bool) {
			yield(1, 7)
			yieldReturned = true
		})
	}); recovered == nil || yieldReturned {
		log.Fatal("insert into nil failed to panic at the first assignment")
	}
	maps.Insert(nilMap, func(func(int, int) bool) {})

	empty := maps.Collect(func(func(int, int) bool) {})
	another := maps.Collect(func(func(int, int) bool) {})
	expectMap("first empty collection", empty, table{})
	expectMap("second empty collection", another, table{})
	empty[2] = 9
	expectMap("independent empty collection", another, table{})
	collected := maps.Collect(func(yield func(int, int) bool) {
		yield(1, 41)
		yield(3, -9)
		yield(1, 7)
	})
	expectMap("populated collection", collected, table{1: 7, 3: -9})
	var returned map[int]int
	if recovered := panicValue(func() { returned = maps.Collect(produce) }); recovered != panicToken || returned != nil {
		log.Fatalf("collect returned %v with panic %v, want producer panic without a return", returned, recovered)
	}
	fmt.Println("Map write controls passed for overwrite, untouched keys, nil assignments, and producer panic")
}
