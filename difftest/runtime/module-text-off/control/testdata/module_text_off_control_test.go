package runtime_test

import (
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanModuleTextOffControl(t *testing.T) {
	if runtime.GOARCH == "wasm" {
		t.Skip("native text offsets only")
	}
	const base uintptr = 0x1000
	sections := []runtime.GoLeanOffsetSection{
		{Start: 5, End: 10, Base: 0x2010},
		{Start: 40, End: 44, Base: 0x2015},
		{Start: 70, End: 73, Base: 0x3020},
		{Start: 90, End: 93, Base: 0x4030},
	}
	type fixture struct {
		pc     uintptr
		table  []runtime.GoLeanOffsetSection
		offset uint32
		ok     bool
	}
	fixtures := []fixture{
		{0x0ffe, nil, 0xfffffffe, true},
		{0x2011, sections[:1], 0x1011, true},
		{0x200f, sections, 0, false},
		{0x2010, sections, 5, true},
		{0x2014, sections, 9, true},
		{0x2015, sections, 40, true},
		{0x2018, sections, 43, true},
		{0x2019, sections, 0, false},
		{0x3020, sections, 70, true},
		{0x3023, sections, 0, false},
		{0x4030, sections, 90, true},
		{0x4033, sections, 93, true},
		{0x4034, sections, 0x3034, true},
	}
	if strconv.IntSize == 64 {
		wide := uint64(0x100001007)
		fixtures = append(fixtures, fixture{uintptr(wide), nil, 7, true})
	}
	offset := func(mode int, pc uintptr, table []runtime.GoLeanOffsetSection) (uint32, bool) {
		if mode == 0 {
			return runtime.GoLeanModuleTextOff(base, pc, table)
		}
		contiguous := uint32(pc - base)
		if len(table) <= 1 {
			if mode == 5 && pc < base {
				return 0, true
			}
			return contiguous, true
		}
		for i, s := range table {
			if pc < s.Base {
				if mode == 3 {
					return contiguous, true
				}
				return 0, false
			}
			end := s.Base + s.End - s.Start
			inclusive := mode == 1 || mode != 2 && i == len(table)-1
			if pc < end || inclusive && pc == end {
				return uint32(pc - s.Base + s.Start), true
			}
		}
		if mode == 4 {
			return 0, false
		}
		return contiguous, true
	}
	for mode, want := range []int{0, 3, 1, 3, 1, 1} {
		failures := 0
		for _, w := range fixtures {
			got, ok := offset(mode, w.pc, w.table)
			if ok != w.ok || got != w.offset {
				failures++
				if mode == 0 {
					t.Logf("PC %#x: got %#x %t, want %#x %t", w.pc, got, ok, w.offset, w.ok)
				}
			}
		}
		if failures != want {
			t.Errorf("mode %d: %d failures, want %d", mode, failures, want)
		}
	}
}
