package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"math/big"
	"math/rand/v2"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type accessProfile struct {
	rect    image.Rectangle
	point   image.Point
	stride  int
	backing []byte
	length  int
}

func rectangleText(r image.Rectangle) string {
	return fmt.Sprintf("%d %d %d %d", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
}

func capture(f func() string, expectedPanic func(any) bool) (result string) {
	defer func() {
		if failure := recover(); failure != nil {
			if !expectedPanic(failure) {
				panic(failure)
			}
			result = "panic"
		}
	}()
	return f()
}

func construct(r image.Rectangle) string {
	return capture(func() string {
		p := image.NewNRGBA64(r)
		fill := byte(0)
		if p.Pix == nil {
			log.Fatal("NewNRGBA64 returned a nil buffer")
		}
		for _, b := range p.Pix {
			fill |= b
		}
		return fmt.Sprintf("%s | %d %d %d %d", rectangleText(p.Rect), p.Stride, len(p.Pix), cap(p.Pix), fill)
	}, func(failure any) bool {
		return failure == "image: NewNRGBA64 Rectangle has huge or negative dimensions"
	})
}

func constructorSpec(r image.Rectangle) string {
	dx, dy := r.Max.X-r.Min.X, r.Max.Y-r.Min.Y
	stride := new(big.Int).Mul(big.NewInt(int64(dx)), big.NewInt(8))
	length := new(big.Int).Mul(stride, big.NewInt(int64(dy)))
	if dx < 0 || dy < 0 || stride.BitLen() > 64 || length.Cmp(big.NewInt(math.MaxInt)) > 0 {
		return "panic"
	}
	if length.Int64() > 4096 {
		log.Fatalf("fixture would allocate %s bytes for %s", length, rectangleText(r))
	}
	return fmt.Sprintf("%s | %d %s %s 0", rectangleText(r), int(stride.Uint64()), length, length)
}

func compareAccess(p accessProfile) (input, want string) {
	r, point := p.rect, p.point
	img := image.NRGBA64{Rect: r, Stride: p.stride, Pix: p.backing[:p.length]}
	if img.ColorModel() != color.NRGBA64Model {
		log.Fatalf("ColorModel returned %T with incorrect identity", img.ColorModel())
	}
	offset := (point.Y-r.Min.Y)*p.stride + 8*(point.X-r.Min.X)
	gotHeader := fmt.Sprintf("%s | NRGBA64 | %d", rectangleText(img.Bounds()), img.PixOffset(point.X, point.Y))
	wantHeader := fmt.Sprintf("%s | NRGBA64 | %d", rectangleText(r), offset)
	boundsPanic := func(failure any) bool {
		resource, ok := failure.(runtime.Error)
		return ok && strings.HasPrefix(resource.Error(), "runtime error: slice bounds out of range")
	}
	raw := capture(func() string {
		c := img.NRGBA64At(point.X, point.Y)
		return fmt.Sprintf("%d %d %d %d", c.R, c.G, c.B, c.A)
	}, boundsPanic)
	c16 := capture(func() string {
		c := img.RGBA64At(point.X, point.Y)
		return fmt.Sprintf("%d %d %d %d", c.R, c.G, c.B, c.A)
	}, boundsPanic)
	at := capture(func() string {
		c, ok := img.At(point.X, point.Y).(color.NRGBA64)
		if !ok {
			log.Fatal("NRGBA64.At returned a non-NRGBA64 color")
		}
		return fmt.Sprintf("NRGBA64 %d %d %d %d", c.R, c.G, c.B, c.A)
	}, boundsPanic)

	wantRaw, want16, wantAt := "panic", "panic", "panic"
	var pixel [8]byte
	inside := r.Min.X <= point.X && point.X < r.Max.X && r.Min.Y <= point.Y && point.Y < r.Max.Y
	fits := offset >= 0 && offset <= len(p.backing)-8
	if !inside || fits {
		if inside {
			copy(pixel[:], p.backing[offset:offset+8])
		}
		r, g, b, alpha := binary.BigEndian.Uint16(pixel[:2]), binary.BigEndian.Uint16(pixel[2:4]),
			binary.BigEndian.Uint16(pixel[4:6]), binary.BigEndian.Uint16(pixel[6:])
		wantRaw = fmt.Sprintf("%d %d %d %d", r, g, b, alpha)
		product := func(channel uint16) uint64 { return uint64(channel) * uint64(alpha) / 65535 }
		want16 = fmt.Sprintf("%d %d %d %d", product(r), product(g), product(b), alpha)
		wantAt = "NRGBA64 " + wantRaw
	}

	var row strings.Builder
	fmt.Fprintf(&row, "1 %d %s %d %d %d", strconv.IntSize, rectangleText(r), p.stride, point.X, point.Y)
	for _, b := range p.backing {
		fmt.Fprintf(&row, " %d", b)
	}
	input = row.String()
	want = strings.Join([]string{wantHeader, wantRaw, want16, wantAt}, " | ")
	got := strings.Join([]string{gotHeader, raw, c16, at}, " | ")
	if got != want {
		log.Fatalf("access profile %s, len=%d: Go=%q, want %q", input, p.length, got, want)
	}
	return input, want
}

func main() {
	log.SetFlags(0)
	var input strings.Builder
	var rows []string
	var constructors, accesses int
	addConstructor := func(r image.Rectangle) {
		want := constructorSpec(r)
		if got := construct(r); got != want {
			log.Fatalf("construct %s: Go=%q, want %q", rectangleText(r), got, want)
		}
		fmt.Fprintf(&input, "0 %d %s\n", strconv.IntSize, rectangleText(r))
		rows = append(rows, want)
		constructors++
	}
	addAccess := func(p accessProfile) {
		row, want := compareAccess(p)
		fmt.Fprintln(&input, row)
		rows = append(rows, want)
		accesses++
	}

	for _, x := range []int{math.MinInt, math.MinInt / 4, -1, 0, 1, math.MaxInt / 8, math.MaxInt} {
		for _, y := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
			if x == math.MaxInt/8 && y == 1 {
				continue
			}
			addConstructor(image.Rectangle{Max: image.Point{X: x, Y: y}})
		}
		for _, stride := range []int{math.MinInt, -4, 0, 3, 4, 8, math.MaxInt} {
			point := image.Pt(x, 1)
			addAccess(accessProfile{rect: image.Rect(math.MinInt, 0, math.MaxInt, 3), point: point,
				stride: stride, backing: []byte{0, 1, 127, 128, 254, 255, 17, 33}, length: 1})
		}
	}
	for capacity := range 20 {
		for length := 0; length <= capacity; length++ {
			addAccess(accessProfile{rect: image.Rect(0, 0, 3, 1), point: image.Pt(1, 0),
				stride: 24, backing: []byte{0, 1, 127, 128, 254, 255, 17, 33, 5, 6, 9, 13, 144, 255, 11, 19, 129, 25, 16}[:capacity:capacity], length: length})
		}
	}

	for alphaByte := range 256 {
		for _, alpha := range []uint16{uint16(alphaByte), uint16(alphaByte * 257), uint16(65280 + alphaByte)} {
			backing := []byte{255, 255, 128, 1, 0, 1, byte(alpha >> 8), byte(alpha)}
			addAccess(accessProfile{rect: image.Rect(0, 0, 1, 1), stride: 8, backing: backing, length: 8})
		}
	}

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for i := range 16800 {
			origin := image.Point{X: int(random.Uint64()), Y: int(random.Uint64())}
			dx, dy := random.IntN(21)-4, random.IntN(21)-4
			switch i % 4 {
			case 1:
				dx, dy = int(random.Uint64()), 0
			case 2:
				dx, dy = 0, int(random.Uint64())
			case 3:
				dx, dy = int(random.Uint64())|math.MinInt, int(random.Uint64())
			}
			addConstructor(image.Rectangle{Min: origin, Max: origin.Add(image.Pt(dx, dy))})

			rect := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(random.IntN(9), random.IntN(9)))}
			point := origin.Add(image.Pt(random.IntN(13)-3, random.IntN(13)-3))
			stride := random.IntN(40) - 4
			if i%4 == 0 {
				point = image.Point{X: int(random.Uint64()), Y: int(random.Uint64())}
				stride = int(random.Uint64())
			}
			backing := make([]byte, random.IntN(65))
			for j := range backing {
				backing[j] = byte(random.Uint32())
			}
			addAccess(accessProfile{rect: rect, point: point, stride: stride, backing: backing, length: random.IntN(len(backing) + 1)})
		}
	}

	for i, got := range check.LeanRows("godiff-image-nrgba64-access", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d NewNRGBA64 cases and %d per NRGBA64 accessor matched in Go and Lean\n", constructors, accesses)
}
