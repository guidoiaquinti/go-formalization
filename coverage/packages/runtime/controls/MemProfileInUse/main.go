package main

import (
	"fmt"
	"log"
	"math"
	"runtime"
)

type result struct{ bytes, objects int64 }

func main() {
	cases := []struct {
		allocBytes, freeBytes, allocObjects, freeObjects int64
		want                                             result
	}{
		{10, 3, -8, 2, result{7, -10}},
		{math.MinInt64, 1, math.MaxInt64, -1, result{math.MaxInt64, math.MinInt64}},
		{math.MaxInt64, -1, math.MinInt64, 1, result{math.MinInt64, math.MaxInt64}},
		{4, 4, 0, 0, result{0, 0}},
		{-1, math.MinInt64, 1, math.MaxInt64, result{math.MaxInt64, math.MinInt64 + 2}},
		{0, -1, 7, 9, result{1, -2}},
	}
	var sumFailures, swapFailures int
	for i, c := range cases {
		record := runtime.MemProfileRecord{
			AllocBytes: c.allocBytes, FreeBytes: c.freeBytes,
			AllocObjects: c.allocObjects, FreeObjects: c.freeObjects,
		}
		got := result{record.InUseBytes(), record.InUseObjects()}
		if got != c.want {
			log.Fatalf("case %d: Go returned %+v, want %+v", i, got, c.want)
		}
		if (result{c.allocBytes + c.freeBytes, c.allocObjects + c.freeObjects}) != c.want {
			sumFailures++
		}
		if (result{got.objects, got.bytes}) != c.want {
			swapFailures++
		}
	}
	if sumFailures != 6 || swapFailures != 5 {
		log.Fatalf("unexpected failure counts: addition=%d swapped counters=%d", sumFailures, swapFailures)
	}
	fmt.Println("Go matched all six records. Addition failed six, and swapping counter pairs failed five.")
}
