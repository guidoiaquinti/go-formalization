package main

import (
	"fmt"
	"log"
	"runtime"
	"strings"
	"sync"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	depth, slots, yields int
	exit                 bool
}

func (f fixture) frame(level int, events *[]string) {
	*events = append(*events, fmt.Sprintf("enter:%d", level))
	for slot := range f.slots {
		defer func() {
			status := "nil"
			if recover() != nil {
				status = "non-nil"
			}
			*events = append(*events, fmt.Sprintf("defer:%d:%d:%s", level, slot, status))
		}()
	}

	if level > 0 {
		f.frame(level-1, events)
	} else if f.exit {
		*events = append(*events, "exit")
		runtime.Goexit()
	} else {
		for call := range f.yields {
			*events = append(*events, fmt.Sprintf("yield:%d", call))
			runtime.Gosched()
			*events = append(*events, fmt.Sprintf("resume:%d", call))
		}
	}
	*events = append(*events, fmt.Sprintf("leave:%d", level))
}

func (f fixture) observe() string {
	var events []string
	var worker sync.WaitGroup
	ready, release := make(chan struct{}), make(chan struct{})
	worker.Add(1)
	go func() {
		defer worker.Done()
		close(ready)
		<-release
		f.frame(f.depth, &events)
	}()
	<-ready
	close(release)
	worker.Wait()
	return strings.Join(events, ",")
}

func (f fixture) expected() string {
	var events []string
	for level := f.depth; level >= 0; level-- {
		events = append(events, fmt.Sprintf("enter:%d", level))
	}
	if f.exit {
		events = append(events, "exit")
	} else {
		for call := range f.yields {
			events = append(events, fmt.Sprintf("yield:%d", call), fmt.Sprintf("resume:%d", call))
		}
	}

	for level := 0; level <= f.depth; level++ {
		if !f.exit {
			events = append(events, fmt.Sprintf("leave:%d", level))
		}
		for slot := f.slots - 1; slot >= 0; slot-- {
			events = append(events, fmt.Sprintf("defer:%d:%d:nil", level, slot))
		}
	}
	return strings.Join(events, ",")
}

func main() {
	var input strings.Builder
	var wants []string
	run := func(action string, f fixture) {
		want := f.expected()
		if got := f.observe(); got != want {
			log.Fatalf("%s %+v: Go = %q, want %q", action, f, got, want)
		}
		fmt.Fprintf(&input, "%s %d %d %d\n", action, f.depth, f.slots, f.yields)
		wants = append(wants, want)
	}
	for depth := 0; depth <= 4; depth++ {
		for slots := 0; slots <= 4; slots++ {
			run("exit", fixture{depth: depth, slots: slots, exit: true})
			for yields := 1; yields <= 3; yields++ {
				run("yield", fixture{depth: depth, slots: slots, yields: yields})
			}
		}
	}
	for i, got := range check.LeanRows("godiff-runtime-goroutine-control", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic goroutine traces.\n", len(wants))
}
