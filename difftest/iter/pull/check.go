package main

import (
	"fmt"
	"iter"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type script struct {
	values []int
	stop   []bool
}

type producerState struct {
	started, finished bool
	resumed           int
}

func (s producerState) trace(result string) string {
	return fmt.Sprintf("%s:%t:%d:%t", result, s.started, s.resumed, s.finished)
}

func exercise(c script, pair bool) string {
	var status producerState
	produce := func(yield func(int) bool) {
		status.started = true
		defer func() { status.finished = true }()
		for _, value := range c.values {
			if !yield(value) {
				return
			}
			status.resumed++
		}
	}
	var next func() string
	var stop func()
	zero := "0,false"
	if pair {
		step, finish := iter.Pull2(func(yield func(int, int) bool) {
			produce(func(value int) bool { return yield(value, -value-1) })
		})
		next = func() string {
			key, value, ok := step()
			return fmt.Sprintf("%d,%d,%t", key, value, ok)
		}
		stop, zero = finish, "0,0,false"
	} else {
		step, finish := iter.Pull(produce)
		next = func() string {
			value, ok := step()
			return fmt.Sprintf("%d,%t", value, ok)
		}
		stop = finish
	}
	defer stop()
	var result []string
	for _, finish := range c.stop {
		value := zero
		if finish {
			stop()
		} else {
			value = next()
		}
		result = append(result, status.trace(value))
	}
	return strings.Join(result, " ")
}

func reference(c script, pair bool) string {
	var result []string
	cursor, ended := 0, false
	var state producerState
	for _, finish := range c.stop {
		value, ok := 0, false
		if !ended {
			if finish {
				ended, state.finished = true, state.started
			} else {
				state.started = true
				state.resumed = cursor
				if cursor == len(c.values) {
					ended, state.finished = true, true
				} else {
					value, ok = c.values[cursor], true
					cursor++
				}
			}
		}
		if pair {
			other := 0
			if ok {
				other = -value - 1
			}
			result = append(result, state.trace(fmt.Sprintf("%d,%d,%t", value, other, ok)))
		} else {
			result = append(result, state.trace(fmt.Sprintf("%d,%t", value, ok)))
		}
	}
	return strings.Join(result, " ")
}

func main() {
	var edges []script
	for length := range 6 {
		values := []int{0, -1, 1, 217, -491}[:length]
		for mask := range 128 {
			ops := make([]bool, 7)
			for i := range ops {
				ops[i] = mask&(1<<i) != 0
			}
			edges = append(edges, script{values, ops})
		}
	}
	check.CompareSamples("godiff-iter-pull", edges, sample, func(c script) string {
		row := strconv.AppendInt(nil, int64(len(c.values)), 10)
		for _, value := range c.values {
			row = strconv.AppendInt(append(row, ' '), int64(value), 10)
		}
		for _, stop := range c.stop {
			if stop {
				row = append(row, ' ', '1')
			} else {
				row = append(row, ' ', '0')
			}
		}
		return string(row)
	}, func(c script) string {
		return exercise(c, false) + " | " + exercise(c, true)
	}, func(c script) string {
		return reference(c, false) + " | " + reference(c, true)
	})
}

func sample(random *rand.Rand, i int) script {
	values := make([]int, random.Intn(24))
	for j := range values {
		values[j] = int(int32(random.Uint32()))
	}
	ops := make([]bool, 1+random.Intn(32))
	if i%2 == 0 {
		for j := range ops {
			ops[j] = random.Intn(8) == 0
		}
	}
	return script{values, ops}
}
