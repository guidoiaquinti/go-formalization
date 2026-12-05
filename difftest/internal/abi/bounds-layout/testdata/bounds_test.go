package abi_test

import (
	"bufio"
	"fmt"
	"internal/abi"
	"os"
	"testing"
)

func abiFlag(v bool) int {
	if v {
		return 1
	}
	return 0
}

func abiOutcome(f func() string) (out string) {
	defer func() {
		if failure := recover(); failure != nil {
			out = fmt.Sprint(failure)
		}
	}()
	return f()
}

func TestGoLeanABIBoundsLayout(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_ABI_BOUNDS_LAYOUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(input, got, want string) {
		t.Helper()
		if got != want {
			t.Fatalf("profile %s: Go returned %q, want %q", input, got, want)
		}
		fmt.Fprintf(rows, "%s|%s\n", input, want)
	}
	for width, want := range map[int]string{4: "32", 8: "48"} {
		emit(fmt.Sprintf("0 %d", width), fmt.Sprint(abi.CommonSize(width)), want)
	}
	limits := []int{32, 16}
	for code := range 9 {
		for signed := range 2 {
			for xr, xmax := range limits {
				for yr, ymax := range limits {
					for x := range xmax {
						for y := range ymax {
							xPayload := x
							if xr == 1 {
								xPayload = 2*x + signed
							}
							value := 9*(xr+2*yr+4*xPayload+128*y) + code
							got := abi.BoundsEncode(abi.BoundsErrorCode(code), signed != 0, xr != 0, yr != 0, x, y)
							emit(fmt.Sprintf("1 %d %d %d %d %d %d", code, signed, xr, yr, x, y), fmt.Sprint(got), fmt.Sprint(value))
						}
					}
				}
			}
		}
	}
	for _, c := range []struct {
		xr, yr bool
		x, y   int
		want   string
	}{{true, false, -1, 0, "bad xReg"}, {true, false, 16, 0, "bad xReg"},
		{false, false, -1, 0, "bad xConst"}, {false, false, 32, 0, "bad xConst"},
		{false, true, 0, -1, "bad yReg"}, {false, true, 0, 16, "bad yReg"},
		{false, false, 0, -1, "bad yConst"}, {false, false, 0, 32, "bad yConst"}} {
		got := abiOutcome(func() string {
			return fmt.Sprint(abi.BoundsEncode(abi.BoundsIndex, false, c.xr, c.yr, c.x, c.y))
		})
		emit(fmt.Sprintf("1 0 0 %d %d %d %d", abiFlag(c.xr), abiFlag(c.yr), c.x, c.y), got, c.want)
	}
	decode := func(input int, want string) {
		got := abiOutcome(func() string {
			code, signed, xr, yr, x, y := abi.BoundsDecode(input)
			return fmt.Sprintf("%d %d %d %d %d %d", code, abiFlag(signed), abiFlag(xr), abiFlag(yr), x, y)
		})
		emit(fmt.Sprintf("2 %d", input), got, want)
	}
	for packed := range 4096 {
		xr, yr := packed%2, (packed/2)%2
		x, y := (packed/4)%32, packed/128
		signed := 0
		if xr == 1 {
			signed, x = x%2, x/2
		}
		for code := range 9 {
			want := "BoundsDecode decoding error"
			if yr == 0 || y < 16 {
				want = fmt.Sprintf("%d %d %d %d %d %d", code, signed, xr, yr, x, y)
			}
			decode(9*packed+code, want)
		}
	}
	for _, input := range []int{9 * 4096, 9*4096 + 8, 65535} {
		decode(input, "BoundsDecode decoding error")
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
