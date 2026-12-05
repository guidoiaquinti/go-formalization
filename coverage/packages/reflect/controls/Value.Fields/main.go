package main

import (
	"fmt"
	"log"
	"reflect"
	"slices"
)

func nonStructPanic() (recovered any) {
	defer func() { recovered = recover() }()
	_ = reflect.ValueOf(1).Fields()
	return
}

func main() {
	type record struct {
		Z int `json:"z"`
		A int
	}
	item := record{Z: 5, A: 7}
	fields := reflect.ValueOf(&item).Elem().Fields()
	var names []string
	for meta, value := range fields {
		names = append(names, meta.Name)
		if meta.Name == "Z" {
			if meta.Tag.Get("json") != "z" || !value.CanSet() {
				log.Fatal("first field lost its tag or settable access")
			}
			value.SetInt(11)
			item.A = 13
		} else if value.Int() != 13 {
			log.Fatal("later field did not observe the updated receiver")
		}
	}
	want := []string{"Z", "A"}
	if !slices.Equal(names, want) || item.Z != 11 {
		log.Fatalf("field order or backing alias incorrect: %v, %+v", names, item)
	}

	count := 0
	fields(func(reflect.StructField, reflect.Value) bool {
		count++
		return false
	})
	if count != 1 || nonStructPanic() != "reflect: Fields of non-struct type int" {
		log.Fatal("iterator failed to stop or validate the receiver eagerly")
	}
	reversed := slices.Clone(names)
	slices.Reverse(reversed)
	if slices.Equal(reversed, want) || len(names) == count {
		log.Fatal("control did not distinguish reversed order or ignored stop")
	}
	fmt.Println("Fields control passed and distinguished reversed traversal and ignoring callback stop.")
}
