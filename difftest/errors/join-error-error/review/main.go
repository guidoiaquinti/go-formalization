package main

import (
	"errors"
	"fmt"
	"log"
	"slices"
)

type delegate struct {
	id    int
	text  string
	calls *[]int
	fail  any
}

func (e delegate) Error() string {
	*e.calls = append(*e.calls, e.id)
	if e.fail != nil {
		panic(e.fail)
	}
	return e.text
}

func main() {
	var calls []int
	first := delegate{id: 1, text: "\x00\xff", calls: &calls}
	second := delegate{id: 2, calls: &calls}
	third := delegate{id: 3, text: "\xfe", calls: &calls}
	if got := errors.Join(first, second, third).Error(); got != "\x00\xff\n\n\xfe" ||
		!slices.Equal(calls, []int{1, 2, 3}) {
		log.Fatal("join Error must preserve byte order and separators, including an empty middle slot")
	}
	for _, failure := range []int{2, 4} {
		calls = nil
		marker := new(int)
		children := []error{first, second, third,
			delegate{id: 4, calls: &calls}, delegate{id: 5, calls: &calls}}
		child := children[failure-1].(delegate)
		child.fail = marker
		children[failure-1] = child
		recovered := func() (value any) {
			defer func() { value = recover() }()
			errors.Join(children...).Error()
			return nil
		}()
		wantCalls := []int{1, 2, 3, 4}[:failure]
		if recovered != marker || !slices.Equal(calls, wantCalls) {
			log.Fatalf("join Error failed to stop at child %d: recovered original panic=%t, calls=%v", failure, recovered == marker, calls)
		}
	}
	fmt.Println("join Error controls passed and distinguish separator skipping and continued traversal after panic")
}
