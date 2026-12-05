package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math/rand/v2"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type callbackColor struct {
	channels color.RGBA64
	calls    int
	fail     bool
}

type callbackPanic struct{}

func (c *callbackColor) RGBA() (uint32, uint32, uint32, uint32) {
	c.calls++
	if c.fail {
		panic(callbackPanic{})
	}
	return c.channels.RGBA()
}

func capture(f func() string) (result string) {
	defer func() {
		if failure := recover(); failure != nil {
			switch e := failure.(type) {
			case callbackPanic:
				result = "callback"
			case runtime.Error:
				if strings.Contains(e.Error(), "bounds out of range") || strings.Contains(e.Error(), "index out of range") {
					result = "bounds"
					return
				}
				panic(failure)
			default:
				panic(failure)
			}
		}
	}()
	return f()
}

func byteText(bytes []byte) string {
	var result strings.Builder
	for i, b := range bytes {
		if i > 0 {
			result.WriteByte(',')
		}
		result.WriteString(strconv.Itoa(int(b)))
	}
	return result.String()
}

type profile struct {
	rect     image.Rectangle
	clip     image.Rectangle
	stride   int
	backing  []byte
	length   int
	mode     int
	channels color.RGBA64
}

func (p profile) offset(at image.Point) int {
	return (at.Y-p.rect.Min.Y)*p.stride + (at.X-p.rect.Min.X)*4
}

func (p profile) image() (*image.CMYK, []byte) {
	bytes := slices.Clone(p.backing)
	return &image.CMYK{Rect: p.rect, Stride: p.stride, Pix: bytes[:p.length:len(bytes)]}, bytes
}

func (p profile) setters() (string, string) {
	point := p.clip.Min
	x, y := point.X, point.Y
	img, bytes := p.image()
	c := p.channels
	low := color.CMYK{C: byte(c.R), M: byte(c.G), Y: byte(c.B), K: byte(c.A)}
	r, g, b := int(c.R>>8), int(c.G>>8), int(c.B>>8)
	bright := max(r, g, b)
	high := color.CMYK{K: byte(255 - bright)}
	if bright != 0 {
		high.C = byte(255 * (bright - r) / bright)
		high.M = byte(255 * (bright - g) / bright)
		high.Y = byte(255 * (bright - b) / bright)
	}
	callback := &callbackColor{channels: c, fail: p.mode == 2}
	input := color.Color(callback)
	setColor := high
	if p.mode == 0 {
		input, setColor = low, low
	}
	set := capture(func() string { img.Set(x, y, input); return "ok" })
	gotSet := fmt.Sprintf("%d:%s:%s", callback.calls, set, byteText(bytes))

	img, bytes = p.image()
	set8 := capture(func() string { img.SetCMYK(x, y, low); return "ok" }) + ":" + byteText(bytes)
	img, bytes = p.image()
	set16 := capture(func() string { img.SetRGBA64(x, y, c); return "ok" }) + ":" + byteText(bytes)

	inside := x >= p.rect.Min.X && x < p.rect.Max.X && y >= p.rect.Min.Y && y < p.rect.Max.Y
	offset := p.offset(point)
	spec := func(value color.CMYK, callbackFailure bool) string {
		if !inside {
			return "ok:" + byteText(p.backing)
		}
		if callbackFailure {
			return "callback:" + byteText(p.backing)
		}
		if offset < 0 || offset > len(p.backing)-4 {
			return "bounds:" + byteText(p.backing)
		}
		bytes := slices.Clone(p.backing)
		copy(bytes[offset:], []byte{value.C, value.M, value.Y, value.K})
		return "ok:" + byteText(bytes)
	}
	calls := 0
	if inside && p.mode != 0 {
		calls = 1
	}
	wantSet := fmt.Sprintf("%d:%s", calls, spec(setColor, p.mode == 2))
	return strings.Join([]string{gotSet, set8, set16}, " | "),
		strings.Join([]string{wantSet, spec(low, false), spec(high, false)}, " | ")
}

func viewText(r image.Rectangle, stride, length int, bytes []byte) string {
	return fmt.Sprintf("%d %d %d %d %d %d %d:%s", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y,
		stride, length, len(bytes), byteText(bytes))
}

func (p profile) subImage() (string, string) {
	img, bytes := p.image()
	minimum := image.Pt(max(p.rect.Min.X, p.clip.Min.X), max(p.rect.Min.Y, p.clip.Min.Y))
	maximum := image.Pt(min(p.rect.Max.X, p.clip.Max.X), min(p.rect.Max.Y, p.clip.Max.Y))
	empty := minimum.X >= maximum.X || minimum.Y >= maximum.Y
	offset := p.offset(minimum)
	want := "bounds"
	if empty {
		want = "empty"
	} else if offset >= 0 && offset <= p.length {
		want = viewText(image.Rectangle{Min: minimum, Max: maximum}, p.stride, p.length-offset, p.backing[offset:])
	}
	got := capture(func() string {
		sub, ok := img.SubImage(p.clip).(*image.CMYK)
		if !ok {
			log.Fatal("SubImage returned a non-CMYK image")
		}
		if sub.Pix == nil && sub.Rect == (image.Rectangle{}) && sub.Stride == 0 {
			return "empty"
		}
		pix := sub.Pix[:cap(sub.Pix)]
		result := viewText(sub.Rect, sub.Stride, len(sub.Pix), pix)
		if offset >= 0 && offset < len(bytes) && len(pix) > 0 {
			pix[0] ^= 0xff
			if bytes[offset] != pix[0] {
				log.Fatal("SubImage pixels do not alias their corresponding source bytes")
			}
		}
		return result
	})
	return got, want
}

func (p profile) opaque() (string, string) {
	img, _ := p.image()
	return strconv.FormatBool(img.Opaque()), "true"
}

func main() {
	log.SetFlags(0)
	var input strings.Builder
	var rows []string
	var nilCMYK *image.CMYK
	if !nilCMYK.Opaque() {
		log.Fatal("nil CMYK receiver reported nonopaque")
	}
	fmt.Fprintln(&input, "0")
	rows = append(rows, "true")
	add := func(p profile) {
		c := p.channels
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d",
			strconv.IntSize, p.rect.Min.X, p.rect.Min.Y, p.rect.Max.X, p.rect.Max.Y,
			p.stride, p.length, p.clip.Min.X, p.clip.Min.Y, p.clip.Max.X, p.clip.Max.Y,
			p.mode, c.R, c.G, c.B, c.A)
		for _, b := range p.backing {
			fmt.Fprintf(&row, " %d", b)
		}
		set, wantSet := p.setters()
		sub, wantSub := p.subImage()
		opaque, wantOpaque := p.opaque()
		got := set + " | " + sub + " | " + opaque
		want := wantSet + " | " + wantSub + " | " + wantOpaque
		if got != want {
			log.Fatalf("profile %s: Go=%q, want %q", row.String(), got, want)
		}
		fmt.Fprintln(&input, row.String())
		rows = append(rows, want)
	}

	for _, stride := range []int{-4, 0, 3, 4, 7, 8, 12} {
		for length := range 17 {
			for mode := range 3 {
				for _, alpha := range []byte{0, 255} {
					for _, colorAlpha := range []uint16{0, 1, 0x78ef, 65535} {
						add(profile{rect: image.Rect(-1, -1, 1, 1), clip: image.Rect(-1, 0, 2, 2),
							stride: stride, backing: []byte{0, 1, 127, 255, 254, 255, 17, alpha, 5, 6, 9, 255, 11, 12, 13, 255},
							length: length, mode: mode, channels: color.RGBA64{R: 0x1289, G: 0x34ab, B: 0x56cd, A: colorAlpha}})
					}
				}
			}
		}
	}

	for _, rgb := range []color.RGBA64{{}, {R: 255, G: 1}, {R: 65535, G: 65535, B: 65535}} {
		for mode := range 3 {
			add(profile{rect: image.Rect(0, 0, 1, 1), clip: image.Rect(0, 0, 1, 1),
				stride: 4, backing: []byte{1, 2, 3, 4}, length: 4, mode: mode, channels: rgb})
		}
	}

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for i := range 16800 {
			origin := image.Pt(random.IntN(21)-10, random.IntN(21)-10)
			extent := image.Pt(random.IntN(7)-1, random.IntN(7)-1)
			end := origin.Add(extent)
			rect := image.Rectangle{Min: origin, Max: end}
			point := origin.Add(image.Pt(random.IntN(8)-2, random.IntN(8)-2))
			clip := image.Rectangle{Min: point, Max: point.Add(image.Pt(random.IntN(7)-1, random.IntN(7)-1))}
			stride := extent.X*4 + random.IntN(5)
			if i%2 == 0 {
				stride = random.IntN(36) - 5
			}
			bytes := make([]byte, random.IntN(81))
			for j := range bytes {
				bytes[j] = byte(random.Uint32())
				if i%4 == 0 || (i%4 == 1 && j%4 == 3) {
					bytes[j] = 255
				}
			}
			c := color.RGBA64{R: uint16(random.Uint32()), G: uint16(random.Uint32()),
				B: uint16(random.Uint32()), A: uint16(random.Uint32())}
			add(profile{rect: rect, clip: clip, stride: stride, backing: bytes,
				length: random.IntN(len(bytes) + 1), mode: i % 3, channels: c})
		}
	}
	for i, got := range check.LeanRows("godiff-image-cmyk-mutate", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d cases per CMYK mutator and subimage, plus %d opacity cases matched in Go and Lean\n", len(rows)-1, len(rows))
}
