package main

import (
	"bytes"
	"fmt"
	"iter"
	"os/exec"
	"slices"
	"strings"
)

func main() {
	checkMutants()

	backing := []int{1, 2, 3, 99}
	captured := backing[:3]
	seq := slices.Values(captured)
	captured = append(captured, 88)
	captured = append(captured, 77)
	captured[0] = 100
	backing[1] = 20
	if got := slices.Collect(seq); !slices.Equal(got, []int{1, 20, 3}) {
		panic(fmt.Sprintf("captured view changed: %v", got))
	}
	var first []int
	seq(func(v int) bool {
		first = append(first, v)
		backing[1] = 30
		return false
	})
	if !slices.Equal(first, []int{1}) || !slices.Equal(slices.Collect(seq), []int{1, 30, 3}) {
		panic("false did not stop or restart")
	}
	marker := new(int)
	func() {
		defer func() {
			if recover() != marker {
				panic("callback panic lost identity")
			}
		}()
		seq(func(v int) bool { backing[1] = 40; panic(marker) })
	}()
	if got := slices.Collect(seq); !slices.Equal(got, []int{1, 40, 3}) {
		panic(fmt.Sprintf("panic lost edits: %v", got))
	}
	slices.Values([]int{})(nil)

	cases := []struct{ input, want string }{
		{"0 -1 5 1 2 3", "ok 1 7 8 trace 1 7 8 replay 1 7 8"},
		{"1 0 5 1 2 3", "ok 1 7 3 trace 1 replay 1 7 3"},
		{"2 1 5 1 2 3", "panic 2 1 7 8 trace 1 7 replay 1 7 8"},
		{"3 -1 0", "ok trace replay"},
		{"3 -1 0 9", "nil-panic 9 trace replay 9"},
	}
	var model bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&model, c.input)
	}
	cmd := exec.Command("lean/.lake/build/bin/godiff-slices-values")
	cmd.Stdin = &model
	out, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	rows := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(rows) != len(cases) {
		panic("wrong result count")
	}
	for i, c := range cases {
		if rows[i] != c.want {
			panic(fmt.Sprintf("row %d got %q want %q", i, rows[i], c.want))
		}
	}
	fmt.Println("slices.Values passed five independent model rows and native capture, stop, panic and replay checks")
}

func checkMutants() {
	snapshot := func(s []int) iter.Seq[int] { return slices.Values(slices.Clone(s)) }
	ignoreStop := func(s []int) iter.Seq[int] {
		return func(yield func(int) bool) {
			for _, v := range s {
				yield(v)
			}
		}
	}
	swallowPanic := func(s []int) iter.Seq[int] {
		return func(yield func(int) bool) {
			defer func() { _ = recover() }()
			slices.Values(s)(yield)
		}
	}
	marker := new(int)
	for _, candidate := range []struct {
		name     string
		run      func([]int) iter.Seq[int]
		failures int
	}{
		{"native", slices.Values[[]int, int], 0},
		{"snapshot", snapshot, 2},
		{"ignore stop", ignoreStop, 1},
		{"swallow panic", swallowPanic, 1},
	} {
		backing := []int{1, 2, 3}
		seq := candidate.run(backing)
		backing[1] = 20
		failures := 0
		if !slices.Equal(slices.Collect(seq), []int{1, 20, 3}) {
			failures++
		}
		var seen []int
		seq(func(v int) bool {
			seen = append(seen, v)
			backing[1] = 30
			return false
		})
		if !slices.Equal(seen, []int{1}) {
			failures++
		}
		if !slices.Equal(slices.Collect(seq), []int{1, 30, 3}) {
			failures++
		}
		fault := func() (fault any) {
			defer func() { fault = recover() }()
			seq(func(int) bool { panic(marker) })
			return
		}()
		if fault != marker {
			failures++
		}
		if failures != candidate.failures {
			panic(fmt.Sprintf("%s failed %d Values observations, want %d", candidate.name, failures, candidate.failures))
		}
	}
	fmt.Println("Values snapshot, ignore-stop and swallow-panic mutants failed 2, 1 and 1 observations.")
}
