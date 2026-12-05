package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanModuleTextAddrControl(t *testing.T) {
	if runtime.GOARCH == "wasm" {
		t.Skip("native text addressing only")
	}
	const base, end = 0x1000, 0x5008
	sections := []runtime.GoLeanTextSection{
		{Start: 5, End: 10, Base: 0x2000},
		{Start: 10, End: 14, Base: 0x3000},
		{Start: 20, End: 24, Base: 0x4000},
		{Start: 30, End: 38, Base: 0x5000},
	}
	fixtures := []struct {
		offset   uint32
		sections []runtime.GoLeanTextSection
		expected uintptr
	}{
		{7, nil, 0x1007},
		{7, sections[:1], 0x1007},
		{0, sections, 0x1000},
		{5, sections, 0x2000},
		{9, sections, 0x2004},
		{10, sections, 0x3000},
		{14, sections, 0x100e},
		{20, sections, 0x4000},
		{23, sections, 0x4003},
		{24, sections, 0x1018},
		{30, sections, 0x5000},
		{38, sections, 0x5008},
		{39, sections, 0x1027},
	}
	mutant := func(mode int, off uint32, table []runtime.GoLeanTextSection) uintptr {
		if mode == 0 {
			return runtime.GoLeanModuleTextAddr(base, end, off, table)
		}
		if len(table) <= 1 && mode != 5 {
			return base + uintptr(off)
		}
		for index, section := range table {
			if mode == 4 && index == 2 {
				break
			}
			offset := uintptr(off)
			inclusive := mode == 1 || mode != 2 && index == len(table)-1
			if section.Start <= offset && (offset < section.End || inclusive && offset == section.End) {
				return section.Base + (offset - section.Start)
			}
		}
		if mode == 3 {
			return 0
		}
		return base + uintptr(off)
	}
	for mode, wantFailures := range []int{0, 3, 1, 4, 4, 1} {
		failures := 0
		for _, w := range fixtures {
			got := mutant(mode, w.offset, w.sections)
			if got != w.expected {
				failures++
				if mode == 0 {
					t.Logf("offset %d: address %#x, want %#x", w.offset, got, w.expected)
				}
			}
		}
		if failures != wantFailures {
			t.Errorf("mode %d: %d failures, want %d", mode, failures, wantFailures)
		}
	}
}
