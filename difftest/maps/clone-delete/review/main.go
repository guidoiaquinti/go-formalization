package main

import (
	"fmt"
	"log"
	"maps"
)

type reference struct {
	ptr   *int
	slice []int
}

type referenceMap map[string]reference

func checkReferences() {
	var nilMap referenceMap
	if clone := maps.Clone(nilMap); clone != nil {
		log.Fatal("Clone of nil map returned nonnil map")
	}
	empty := make(referenceMap)
	emptyClone := maps.Clone(empty)
	if emptyClone == nil {
		log.Fatal("Clone of nonnil empty map returned nil")
	}
	emptyClone["new"] = reference{}
	if len(empty) != 0 {
		log.Fatal("writes through an empty clone changed the original map")
	}

	number := 7
	slice := []int{24, 35}
	source := referenceMap{"keep": {&number, slice}, "remove": {}}
	clone := maps.Clone(source)
	entry, present := clone["keep"]
	_, hasRemove := clone["remove"]
	if len(clone) != 2 || !present || !hasRemove || entry.ptr != &number ||
		len(entry.slice) != 2 || &entry.slice[0] != &slice[0] {
		log.Fatalf("Clone lost keys or changed reference values: %v", clone)
	}
	*entry.ptr = 8
	entry.slice[1] = -9
	if got := source["keep"]; *got.ptr != 8 || got.slice[1] != -9 {
		log.Fatal("Clone did not share referenced objects")
	}
	delete(clone, "remove")
	clone["keep"] = reference{}
	if got := source["keep"]; len(source) != 2 || got.ptr != &number || len(got.slice) != 2 {
		log.Fatal("editing entries through the clone changed the original map")
	}
	source["source-only"] = reference{}
	if _, present := clone["source-only"]; present {
		log.Fatal("editing the original changed clone membership")
	}
}

func checkDeletion() {
	type table map[int]int
	var nilMap table
	maps.DeleteFunc(nilMap, func(int, int) bool { return true })
	if nilMap != nil {
		log.Fatal("DeleteFunc changed nil map")
	}

	dst := table{-3: 7, -2: 7, 1: 5, 2: 5, 3: -1, 4: 0}
	alias := dst
	maps.DeleteFunc(dst, func(key, value int) bool { return key%2 != 0 && value > 0 })
	want := table{-2: 7, 2: 5, 3: -1, 4: 0}
	if len(alias) != len(want) {
		log.Fatalf("filtered map = %v, want %v", alias, want)
	}
	for key, value := range want {
		if got, present := alias[key]; !present || got != value {
			log.Fatalf("filtered map[%d] = (%d, %t), want %d", key, got, present, value)
		}
	}
	maps.DeleteFunc(dst, func(int, int) bool { return false })
	if !maps.Equal(dst, want) {
		log.Fatalf("false predicate changed contents: %v", dst)
	}
	maps.DeleteFunc(dst, func(int, int) bool { return true })
	if dst == nil || len(dst) != 0 {
		log.Fatalf("true predicate yielded %v, want nonnil empty map", dst)
	}
	dst[9] = 50
	if alias[9] != 50 {
		log.Fatal("emptied map lost its original identity")
	}
}

func main() {
	checkReferences()
	checkDeletion()
	fmt.Println("Map clone and deletion controls passed for shallow reference values, independent map writes, and pure predicates")
}
