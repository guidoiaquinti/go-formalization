package main

import (
	"encoding/hex"
	"fmt"
	"hash"
	"hash/fnv"
	"log"
	"reflect"
)

func main() {
	// Golden values use the FNV offset basis and the FNV-1 or FNV-1a
	// recurrence for 0x73, reduced modulo the accumulator width.
	tests := []struct {
		name     string
		create   func() hash.Hash
		concrete string
		initial  string
		oneByte  string
	}{
		{"New32", func() hash.Hash { return fnv.New32() }, "sum32", "811c9dc5", "050c5d6c"},
		{"New32a", func() hash.Hash { return fnv.New32a() }, "sum32a", "811c9dc5", "f60c4582"},
		{"New64", func() hash.Hash { return fnv.New64() }, "sum64", "cbf29ce484222325", "af63bd4c8601b7ac"},
		{"New64a", func() hash.Hash { return fnv.New64a() }, "sum64a", "cbf29ce484222325", "af63ee4c86020b22"},
		{"New128", fnv.New128, "sum128", "6c62272e07bb014262b821756295c58d", "d228cb69101a8caf78912b704e4a140c"},
		{"New128a", fnv.New128a, "sum128a", "6c62272e07bb014262b821756295c58d", "d228cb69811a8caf78912b704e4a9f8a"},
	}
	sum := func(h hash.Hash) string { return hex.EncodeToString(h.Sum(nil)) }
	for _, test := range tests {
		first, second := test.create(), test.create()
		for _, h := range []hash.Hash{first, second} {
			typ := reflect.TypeOf(h)
			if typ == nil || typ.Kind() != reflect.Ptr ||
				typ.Elem().PkgPath() != "hash/fnv" || typ.Elem().Name() != test.concrete {
				log.Fatalf("%s produced %v, want *fnv.%s", test.name, typ, test.concrete)
			}
			if got := sum(h); got != test.initial {
				log.Fatalf("%s initial state %s, want %s", test.name, got, test.initial)
			}
		}
		if first == second {
			log.Fatalf("%s reused a digest pointer", test.name)
		}
		n, err := first.Write([]byte{0x73})
		if n != 1 || err != nil || sum(first) != test.oneByte || sum(second) != test.initial {
			log.Fatalf("%s Write returned (%d,%v), states (%s,%s), want (%s,%s)",
				test.name, n, err, sum(first), sum(second), test.oneByte, test.initial)
		}
		third := test.create()
		if third == first || third == second || sum(third) != test.initial {
			log.Fatalf("%s after a write did not create an independent initial digest", test.name)
		}
	}
	fmt.Printf("%d FNV constructor controls passed for concrete types, exact offsets and independent state\n", len(tests))
}
