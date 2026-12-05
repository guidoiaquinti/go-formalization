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

func capture(f func() string) (result string) {
	defer func() {
		if failure := recover(); failure != nil {
			switch e := failure.(type) {
			case runtime.Error:
				if strings.Contains(e.Error(), "nil pointer dereference") {
					result = "callback"
					return
				}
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
	rect    image.Rectangle
	clip    image.Rectangle
	stride  int
	backing []byte
	length  int
	token   int
	palette []int
}

func (p profile) offset(at image.Point) int {
	return (at.Y-p.rect.Min.Y)*p.stride + at.X - p.rect.Min.X
}

func (p profile) image() (*image.Paletted, []byte) {
	bytes := slices.Clone(p.backing)
	return &image.Paletted{Rect: p.rect, Stride: p.stride, Pix: bytes[:p.length:len(bytes)], Palette: p.colors()}, bytes
}

func tokenColor(token int) color.RGBA64 {
	v := uint16(max(token, 0) / 2)
	a := uint16(65535)
	if token >= 0 && token%2 != 0 {
		a = 32768
	}
	return color.RGBA64{R: v, G: v, B: v, A: a}
}

func (p profile) colors() color.Palette {
	palette := make(color.Palette, len(p.palette))
	for i, token := range p.palette {
		if token >= 0 {
			palette[i] = tokenColor(token)
		}
	}
	return palette
}

func (p profile) setters() (string, string) {
	point := p.clip.Min
	x, y := point.X, point.Y
	img, bytes := p.image()
	rgba := tokenColor(p.token)
	var input color.Color = rgba
	if p.token < 0 {
		input = nil
	}
	set := capture(func() string { img.Set(x, y, input); return "ok" }) + ":" + byteText(bytes)
	img, bytes = p.image()
	index := byte(max(p.token, 0))
	setIndex := capture(func() string { img.SetColorIndex(x, y, index); return "ok" }) + ":" + byteText(bytes)
	img, bytes = p.image()
	set16 := capture(func() string { img.SetRGBA64(x, y, rgba); return "ok" }) + ":" + byteText(bytes)

	inside := x >= p.rect.Min.X && x < p.rect.Max.X && y >= p.rect.Min.Y && y < p.rect.Max.Y
	offset := p.offset(point)
	spec := func(value byte, callbackFailure bool) string {
		if !inside {
			return "ok:" + byteText(p.backing)
		}
		if callbackFailure {
			return "callback:" + byteText(p.backing)
		}
		if offset < 0 || offset >= p.length {
			return "bounds:" + byteText(p.backing)
		}
		bytes := slices.Clone(p.backing)
		bytes[offset] = value
		return "ok:" + byteText(bytes)
	}
	square := func(a, b uint16) uint64 {
		delta := int64(a) - int64(b)
		return uint64(delta*delta) >> 2
	}
	nearest, failure := byte(0), false
	var best uint64 = 0xffffffff
	for i, token := range p.palette {
		if token < 0 {
			failure = true
			break
		}
		c := tokenColor(token)
		score := 3*square(c.R, rgba.R) + square(c.A, rgba.A)
		if score < best {
			nearest, best = byte(i), score
			if score == 0 {
				break
			}
		}
	}
	return strings.Join([]string{set, setIndex, set16}, " | "),
		strings.Join([]string{spec(nearest, failure || p.token < 0), spec(index, false), spec(nearest, failure)}, " | ")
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
		sub, ok := img.SubImage(p.clip).(*image.Paletted)
		if !ok {
			log.Fatal("SubImage returned a non-Paletted image")
		}
		if !slices.Equal(sub.Palette, img.Palette) || (len(img.Palette) > 0 && &img.Palette[0] != &sub.Palette[0]) {
			log.Fatal("SubImage changed or detached the palette")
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
	var seen [256]bool
	for y := range rows {
		start, stop := y*p.stride, y*p.stride+columns
		if start < 0 || stop < start || stop > len(p.backing) {
			return got, "bounds"
		}
		for _, pixel := range p.backing[start:stop] {
			seen[pixel] = true
		}
	}
	for i, token := range p.palette {
		if i >= len(seen) {
			return got, "bounds"
		}
		if !seen[i] {
			continue
		}
		if token < 0 {
			return got, "callback"
		}
		if tokenColor(token).A != 65535 {
			return got, "false"
		}
	}
	return got, "true"
}

func main() {
	log.SetFlags(0)
	var input strings.Builder
	var rows []string
	add := func(p profile) {
		var row strings.Builder
		fmt.Fprintf(&row, "%d %d %d %d %d %d %d %d %d %d %d %d %d",
			strconv.IntSize, p.rect.Min.X, p.rect.Min.Y, p.rect.Max.X, p.rect.Max.Y,
			p.stride, p.length, p.clip.Min.X, p.clip.Min.Y, p.clip.Max.X, p.clip.Max.Y,
			p.token, len(p.palette))
		for _, token := range p.palette {
			fmt.Fprintf(&row, " %d", token)
		}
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

	for _, stride := range []int{-4, 0, 1, 2, 4} {
		for length := range 7 {
			for _, palette := range [][]int{nil, {0}, {-1}, {0, 1, -1}, {2, 2, 32768}} {
				for _, token := range []int{-1, 0, 2, 65535} {
					add(profile{rect: image.Rect(-1, -1, 1, 1), clip: image.Rect(-1, 0, 2, 2),
						stride: stride, backing: []byte{0, 1, 2, 0, 255, 0}, length: length,
						token: token, palette: palette})
				}
			}
		}
	}
	large := make([]int, 257)
	for i := range large {
		large[i] = 2 * i
	}
	add(profile{rect: image.Rect(0, 0, 1, 1), clip: image.Rect(0, 0, 1, 1),
		stride: 1, backing: []byte{0}, length: 1, token: 512, palette: large})

	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for i := range 16800 {
			origin := image.Pt(random.IntN(21)-10, random.IntN(21)-10)
			extent := image.Pt(random.IntN(7)-1, random.IntN(7)-1)
			end := origin.Add(extent)
			rect := image.Rectangle{Min: origin, Max: end}
			point := origin.Add(image.Pt(random.IntN(8)-2, random.IntN(8)-2))
			clip := image.Rectangle{Min: point, Max: point.Add(image.Pt(random.IntN(7)-1, random.IntN(7)-1))}
			stride := extent.X + random.IntN(5)
			if i%2 == 0 {
				stride = random.IntN(36) - 5
			}
			bytes := make([]byte, random.IntN(81))
			for j := range bytes {
				bytes[j] = byte(random.IntN(13))
				if i%4 == 0 {
					bytes[j] = 255
				}
			}
			palette := make([]int, random.IntN(10))
			for j := range palette {
				palette[j] = random.IntN(65536)
			}
			if i%6 == 0 && len(palette) > 0 {
				palette[random.IntN(len(palette))] = -1
			}
			token := random.IntN(65536)
			if i%10 == 0 {
				token = -1
			}
			add(profile{rect: rect, clip: clip, stride: stride, backing: bytes,
				length: random.IntN(len(bytes) + 1), token: token, palette: palette})
		}
	}
	for i, got := range check.LeanRows("godiff-image-paletted-mutate", len(rows), strings.NewReader(input.String())) {
		if want := rows[i]; got != want {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d cases per Paletted mutator, subimage and opacity check matched in Go and Lean\n", len(rows))
}
