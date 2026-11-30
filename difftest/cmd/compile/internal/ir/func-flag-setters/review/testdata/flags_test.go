package ir

import "testing"

func TestGoLeanReviewFuncFlagSetters(t *testing.T) {
	cases := []struct {
		name               string
		set                func(*Func, bool)
		setWord, clearWord bitset16
	}{
		{"Dupok", (*Func).SetDupok, 0x8001, 0xfffe},
		{"Wrapper", (*Func).SetWrapper, 0x8002, 0xfffd},
		{"ABIWrapper", (*Func).SetABIWrapper, 0x8004, 0xfffb},
		{"Needctxt", (*Func).SetNeedctxt, 0x8008, 0xfff7},
		{"HasDefer", (*Func).SetHasDefer, 0x8010, 0xffef},
		{"InlinabilityChecked", (*Func).SetInlinabilityChecked, 0x8040, 0xffbf},
		{"NeverReturns", (*Func).SetNeverReturns, 0x8080, 0xff7f},
		{"OpenCodedDeferDisallowed", (*Func).SetOpenCodedDeferDisallowed, 0x8100, 0xfeff},
		{"ClosureResultsLost", (*Func).SetClosureResultsLost, 0x8200, 0xfdff},
		{"IsPackageInit", (*Func).SetIsPackageInit, 0x8400, 0xfbff},
	}
	for _, c := range cases {
		for _, row := range []struct {
			start, want bitset16
			value       bool
		}{{0x8000, c.setWord, true}, {0xffff, c.clearWord, false}} {
			f := Func{flags: row.start}
			f.op = ODCLFUNC
			for pass := 0; pass < 2; pass++ {
				c.set(&f, row.value)
				if f.flags != row.want || f.op != ODCLFUNC {
					t.Fatalf("%s word %#04x -> %t: got %#04x operation %v, want %#04x ODCLFUNC", c.name, row.start, row.value, f.flags, f.op, row.want)
				}
			}
		}
	}
}
