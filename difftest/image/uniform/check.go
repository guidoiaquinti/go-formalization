package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type callbackPanic struct{}

type callbackColor struct {
	channels [4]uint32
	calls    int
	fail     bool
}

func (c *callbackColor) RGBA() (uint32, uint32, uint32, uint32) {
	c.calls++
	if c.fail {
		panic(callbackPanic{})
	}
	return c.channels[0], c.channels[1], c.channels[2], c.channels[3]
}

func capture(f func() string) (result string) {
	defer func() {
		if failure := recover(); failure != nil {
			switch err := failure.(type) {
			case callbackPanic:
				result = "callback-panic"
				return
			case runtime.Error:
				if strings.Contains(err.Error(), "nil pointer dereference") {
					result = "nil-panic"
					return
				}
			}
			panic(failure)
		}
	}()
	return f()
}

func main() {
	log.SetFlags(0)
	var inputs strings.Builder
	var rows []string
	const bounds = "-1000000000 -1000000000 1000000000 1000000000"
	rectText := func(r image.Rectangle) string {
		return fmt.Sprintf("%d %d %d %d", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
	}
	var nilReceiver *image.Uniform
	if model, ok := nilReceiver.ColorModel().(*image.Uniform); !ok || model != nil {
		log.Fatal("ColorModel did not preserve the typed nil receiver")
	}
	if got := rectText(nilReceiver.Bounds()); got != bounds {
		log.Fatalf("nil receiver Bounds=%q, want %q", got, bounds)
	}
	fmt.Fprintln(&inputs, 0)
	rows = append(rows, bounds+" | typed-nil")

	add := func(mode int, c [4]uint32, p image.Point) {
		callback := &callbackColor{channels: c, fail: mode == 3}
		var stored color.Color
		switch mode {
		case 1:
			stored = color.RGBA64{R: uint16(c[0]), G: uint16(c[1]), B: uint16(c[2]), A: uint16(c[3])}
		case 2, 3:
			stored = callback
		}
		u := image.NewUniform(stored)
		poison := &callbackColor{fail: true}
		if u == nil || u.C != stored || u.ColorModel() != u || u.At(p.X, p.Y) != stored || u.Convert(poison) != stored ||
			callback.calls != 0 || poison.calls != 0 {
			log.Fatalf("identity or callback changed for %d %v %v", mode, c, p)
		}
		label := "nil"
		switch mode {
		case 1:
			label = fmt.Sprintf("rgba %d %d %d %d", c[0], c[1], c[2], c[3])
		case 2, 3:
			label = "callback"
		}
		checkCall := func(f func() string, concreteCount int) string {
			before := callback.calls
			value := capture(f)
			calls := callback.calls - before
			if mode == 1 {
				calls = concreteCount
			}
			return fmt.Sprintf("%d:%s", calls, value)
		}
		rgba := checkCall(func() string {
			r, g, b, a := u.RGBA()
			return fmt.Sprintf("%d %d %d %d", r, g, b, a)
		}, 1)
		rgba64 := checkCall(func() string {
			c := u.RGBA64At(p.X, p.Y)
			return fmt.Sprintf("%d %d %d %d", c.R, c.G, c.B, c.A)
		}, 1)
		opacity := checkCall(func() string { return strconv.FormatBool(u.Opaque()) }, 1)
		wantRGBA, want64, wantOpacity := "0:nil-panic", "0:nil-panic", "0:nil-panic"
		switch mode {
		case 1, 2:
			wantRGBA = fmt.Sprintf("1:%d %d %d %d", c[0], c[1], c[2], c[3])
			want64 = fmt.Sprintf("1:%d %d %d %d", c[0]%65536, c[1]%65536, c[2]%65536, c[3]%65536)
			wantOpacity = fmt.Sprintf("1:%t", c[3] == 65535)
		case 3:
			wantRGBA, want64, wantOpacity = "1:callback-panic", "1:callback-panic", "1:callback-panic"
		}
		got := strings.Join([]string{label, rectText(u.Bounds()), "self", label, label, rgba, rgba64, opacity}, " | ")
		want := strings.Join([]string{label, bounds, "self", label, label, wantRGBA, want64, wantOpacity}, " | ")
		row := fmt.Sprintf("%d %d %d %d %d %d %d", mode, c[0], c[1], c[2], c[3], p.X, p.Y)
		if got != want {
			log.Fatalf("profile %s: Go=%q, want %q", row, got, want)
		}
		fmt.Fprintln(&inputs, row)
		rows = append(rows, want)
	}
	for mode := 1; mode <= 4; mode++ {
		for _, alpha := range []uint32{0, 1, 65534, 65535, 65536, 131071, math.MaxUint32} {
			for _, x := range []int{math.MinInt, -1000000000, -1, 0, 999999999, 1000000000, math.MaxInt} {
				c := [4]uint32{1, 255, 65535, alpha}
				if mode == 1 {
					c[3] %= 65536
				}
				add(mode, c, image.Pt(x, ^x))
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for i := range 16800 {
			mode := i%4 + 1
			c := [4]uint32{random.Uint32(), random.Uint32(), random.Uint32(), random.Uint32()}
			if mode == 1 {
				for j := range c {
					c[j] %= 65536
				}
			}
			add(mode, c, image.Pt(int(random.Uint64()), int(random.Uint64())))
		}
	}
	for i, got := range check.LeanRows("godiff-image-uniform", len(rows), strings.NewReader(inputs.String())) {
		if want := rows[i]; got != want {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d cases per Uniform declaration, plus one nil-receiver profile for Bounds and ColorModel, matched in Go and Lean\n", len(rows)-1)
}
