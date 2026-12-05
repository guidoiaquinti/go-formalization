package tracev2_test

import (
	"bytes"
	"fmt"
	"internal/trace/tracev2"
	"math/rand"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanTraceV2EventNames(t *testing.T) {
	var rows bytes.Buffer
	observe := func(names []int, labels []string) {
		t.Helper()
		var specs []tracev2.EventSpec
		if names != nil {
			specs = make([]tracev2.EventSpec, len(names))
		}
		for i, code := range names {
			specs[i] = tracev2.EventSpec{Name: labels[code], IsTimedEvent: i%2 == 0}
		}
		got := tracev2.EventNames(specs)
		fmt.Fprint(&rows, len(labels))
		for _, code := range names {
			fmt.Fprintf(&rows, " %d", code)
		}
		rows.WriteByte('|')
		present := 0
		for query, label := range labels {
			if query > 0 {
				rows.WriteByte(' ')
			}
			last := -1
			for i := len(names) - 1; i >= 0; i-- {
				if names[i] == query {
					last = i
					break
				}
			}
			value, found := got[label]
			if found != (last >= 0) || found && int(value) != last%256 {
				t.Fatalf("names %v, query %q: got (%d, %t), last index %d", names, label, value, found, last)
			}
			if found {
				present++
				fmt.Fprint(&rows, uint8(value))
			} else {
				rows.WriteByte('-')
			}
		}
		if got == nil || len(got) != present {
			t.Fatalf("unexpected map for names %v: %v", names, got)
		}
		rows.WriteByte('\n')
	}
	labels := []string{"", "\x00", "\xff", "é", "a", "A", "absent"}
	observe(nil, labels)
	observe([]int{}, labels)
	observe([]int{0}, labels)
	observe([]int{0, 1, 0, 2, 1}, labels)
	for _, length := range []int{255, 256, 257, 513} {
		names := make([]int, length)
		for i := range names {
			names[i] = i % 5
		}
		observe(names, labels)
	}
	names := make([]int, 0, len(tracev2.Specs()))
	var nativeLabels []string
	codes := make(map[string]int)
	for _, spec := range tracev2.Specs() {
		code, exists := codes[spec.Name]
		if !exists {
			code = len(nativeLabels)
			nativeLabels = append(nativeLabels, spec.Name)
			codes[spec.Name] = code
		}
		names = append(names, code)
	}
	set := tracev2.EventNames(tracev2.Specs())
	for i, spec := range tracev2.Specs() {
		if spec.Name != "" && set[spec.Name] != tracev2.EventType(i) {
			t.Fatal("unexpected event ID " + strconv.Itoa(i))
		}
	}
	observe(names, nativeLabels)
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			names := make([]int, random.Intn(33))
			for i := range names {
				names[i] = random.Intn(len(labels))
			}
			observe(names, labels)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TRACEV2_EVENT_NAMES_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
