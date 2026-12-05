package main

import (
	"fmt"
	"log"
	"runtime"
	"slices"
)

func main() {
	var stackFailures, memFailures, fullFailures, lastZeroFailures int
	for stop := 0; stop <= 32; stop++ {
		var record runtime.StackRecord
		for i := range record.Stack0 {
			record.Stack0[i] = uintptr(i + 1)
		}
		if stop < len(record.Stack0) {
			record.Stack0[stop] = 0
			record.Stack0[len(record.Stack0)-1] = 0
		}

		want := record.Stack0[:stop]
		if !slices.Equal(record.Stack(), want) {
			stackFailures++
		}
		mem := runtime.MemProfileRecord{
			AllocBytes: int64(stop + 32), FreeBytes: int64(stop),
			AllocObjects: 4, FreeObjects: 2, Stack0: record.Stack0,
		}
		if !slices.Equal(mem.Stack(), want) {
			memFailures++
		}
		if !slices.Equal(record.Stack0[:], want) {
			fullFailures++
		}
		last := len(record.Stack0)
		for i := len(record.Stack0) - 1; i >= 0; i-- {
			if record.Stack0[i] == 0 {
				last = i
				break
			}
		}
		if !slices.Equal(record.Stack0[:last], want) {
			lastZeroFailures++
		}
	}
	if stackFailures != 0 || memFailures != 0 || fullFailures != 32 || lastZeroFailures != 31 {
		log.Fatalf("unexpected failure counts: StackRecord=%d MemProfileRecord=%d full record=%d last zero=%d",
			stackFailures, memFailures, fullFailures, lastZeroFailures)
	}
	fmt.Println("33 records per accessor: Go matched every prefix, full-record mutant failed 32, last-zero mutant failed 31.")
}
