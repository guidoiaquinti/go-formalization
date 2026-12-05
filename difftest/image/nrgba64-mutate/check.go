package main

import (
	"encoding/binary"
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
	return (at.Y-p.rect.Min.Y)*p.stride + (at.X-p.rect.Min.X)*8
}

func (p profile) image() (*image.NRGBA64, []byte) {
	bytes := slices.Clone(p.backing)
	return &image.NRGBA64{Rect: p.rect, Stride: p.stride, Pix: bytes[:p.length:len(bytes)]}, bytes
}

func (p profile) setters() (string, string) {
	point := p.clip.Min
	x, y := point.X, point.Y
	img, bytes := p.image()
	c := p.channels
	raw := color.NRGBA64{R: c.R, G: c.G, B: c.B, A: c.A}
	scale := func(channel uint16) uint16 {
		if c.A == 0 || c.A == 65535 {
			return channel
		}
		return uint16(uint64(channel) * 65535 / uint64(c.A))
	}
	scaled := color.NRGBA64{R: scale(c.R), G: scale(c.G), B: scale(c.B), A: c.A}
	setColor := scaled
	if c.A == 0 {
		setColor = color.NRGBA64{}
	}
	callback := &callbackColor{channels: c, fail: p.mode == 2}
	input := color.Color(callback)
	if p.mode == 0 {
		input, setColor = raw, raw
	}
	set := capture(func() string { img.Set(x, y, input); return "ok" })
	gotSet := fmt.Sprintf("%d:%s:%s", callback.calls, set, byteText(bytes))

	img, bytes = p.image()
	setRaw := capture(func() string { img.SetNRGBA64(x, y, raw); return "ok" }) + ":" + byteText(bytes)
	img, bytes = p.image()
	set16 := capture(func() string { img.SetRGBA64(x, y, c); return "ok" }) + ":" + byteText(bytes)

	inside := x >= p.rect.Min.X && x < p.rect.Max.X && y >= p.rect.Min.Y && y < p.rect.Max.Y
	offset := p.offset(point)
	spec := func(value color.NRGBA64, callbackFailure bool) string {
		if !inside {
			return "ok:" + byteText(p.backing)
		}
		if callbackFailure {
			return "callback:" + byteText(p.backing)
		}
		if offset < 0 || offset > len(p.backing)-8 {
			return "bounds:" + byteText(p.backing)
		}
		bytes := slices.Clone(p.backing)
		for i, channel := range []uint16{value.R, value.G, value.B, value.A} {
			binary.BigEndian.PutUint16(bytes[offset+2*i:], channel)
		}
		return "ok:" + byteText(bytes)
	}
	calls := 0
	if inside && p.mode != 0 {
		calls = 1
	}
	wantSet := fmt.Sprintf("%d:%s", calls, spec(setColor, p.mode == 2))
	return strings.Join([]string{gotSet, setRaw, set16}, " | "),
		strings.Join([]string{wantSet, spec(raw, false), spec(scaled, false)}, " | ")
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
		sub, ok := img.SubImage(p.clip).(*image.NRGBA64)
		if !ok {
			log.Fatal("SubImage returned a non-NRGBA64 image")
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
	got := capture(func() string { return strconv.FormatBool(img.Opaque()) })
	columns, rows := p.rect.Max.X-p.rect.Min.X, p.rect.Max.Y-p.rect.Min.Y
	for y := range rows {
		for x := range columns {
			offset := y*p.stride + x*8 + 6
			if offset < 0 || offset >= p.length {
				return got, "bounds"
			}
			if p.backing[offset] != 255 {
				return got, "false"
			}
			if offset+1 >= p.length {
				return got, "bounds"
			}
			if p.backing[offset+1] != 255 {
				return got, "false"
			}
		}
	}
	return got, "true"
}

func main() {
	log.SetFlags(0)
	var input strings.Builder
	var rows []string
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

	for _, stride := range []int{-8, 0, 7, 8, 15, 16, 24} {
		for length := range 33 {
			for mode := range 3 {
				for _, alpha := range []byte{0, 255} {
					for _, colorAlpha := range []uint16{0, 1, 0x78ef, 65535} {
						add(profile{rect: image.Rect(-1, -1, 1, 1), clip: image.Rect(-1, 0, 2, 2),
							stride: stride, backing: []byte{0, 1, 127, 255, 254, 255, 255, alpha, 5, 6, 9, 255, 11, 12, 255, 255, 16, 17, 18, 19, 20, 21, alpha, 255, 24, 25, 26, 27, 28, 29, 255, 255},
							length: length, mode: mode, channels: color.RGBA64{R: 0x1289, G: 0x34ab, B: 0x56cd, A: colorAlpha}})
					}
				}
			}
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
			stride := extent.X*8 + random.IntN(5)
			if i%2 == 0 {
				stride = random.IntN(36) - 5
			}
			bytes := make([]byte, random.IntN(161))
			for j := range bytes {
				bytes[j] = byte(random.Uint32())
				if i%4 == 0 || (i%4 == 1 && j%8 >= 6) {
					bytes[j] = 255
				}
			}
			c := color.RGBA64{R: uint16(random.Uint32()), G: uint16(random.Uint32()),
				B: uint16(random.Uint32()), A: uint16(random.Uint32())}
			add(profile{rect: rect, clip: clip, stride: stride, backing: bytes,
				length: random.IntN(len(bytes) + 1), mode: i % 3, channels: c})
		}
	}
	for i, got := range check.LeanRows("godiff-image-nrgba64-mutate", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d cases per NRGBA64 mutator, subimage and opacity check matched in Go and Lean\n", len(rows))
}
