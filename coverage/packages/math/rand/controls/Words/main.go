package main

import (
	"fmt"
	"log"
	"math/rand"
	"strconv"
)

const sample = int64(0x4000000100000005)

type source struct {
	values []int64
	calls  int
}

func (s *source) Seed(int64) { panic("unexpected Seed") }

func (s *source) Int63() int64 {
	index := s.calls
	s.calls++
	if index >= len(s.values) {
		panic(s)
	}
	return s.values[index]
}

type wideSource struct {
	source
	wideCalls int
}

func (s *wideSource) Uint64() uint64 {
	s.wideCalls++
	return 0xfedcba9876543210
}

func main() {
	intResult := uint64(sample)
	if strconv.IntSize == 32 {
		intResult = 5
	}
	for _, f := range []struct {
		name string
		call func(*rand.Rand) uint64
		want uint64
	}{
		{"Int63", func(r *rand.Rand) uint64 { return uint64(r.Int63()) }, uint64(sample)},
		{"Int31", func(r *rand.Rand) uint64 { return uint64(r.Int31()) }, 0x40000001},
		{"Uint32", func(r *rand.Rand) uint64 { return uint64(r.Uint32()) }, 0x80000002},
		{"Int", func(r *rand.Rand) uint64 { return uint64(r.Int()) }, intResult},
	} {
		s := &source{values: []int64{sample}}
		if got := f.call(rand.New(s)); got != f.want || s.calls != 1 {
			log.Fatalf("%s = %#x after %d pulls, want %#x after one pull", f.name, got, s.calls, f.want)
		}
	}
	fallback := &source{values: []int64{sample, 0x7000000000000007}}
	if got := rand.New(fallback).Uint64(); got != 0x0000000780000002 || fallback.calls != 2 {
		log.Fatalf("fallback Uint64 = %#x after %d pulls", got, fallback.calls)
	}
	wide := new(wideSource)
	if got := rand.New(wide).Uint64(); got != 0xfedcba9876543210 || wide.wideCalls != 1 || wide.calls != 0 {
		log.Fatalf("Source64 Uint64 = %#x, calls (wide=%d, narrow=%d)", got, wide.wideCalls, wide.calls)
	}
	failing := &source{values: []int64{sample}}
	func() {
		defer func() {
			if got := recover(); got != failing || failing.calls != 2 {
				log.Fatalf("fallback second panic = %v after %d pulls", got, failing.calls)
			}
		}()
		rand.New(failing).Uint64()
	}()
	fmt.Println("Seven scripted rand word controls passed")
}
