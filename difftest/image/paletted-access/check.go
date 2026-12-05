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

func rectText(r image.Rectangle) string {
	return fmt.Sprintf("%d %d %d %d", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
}

func capture(f func() string) (result string) {
	defer func() {
		if failure := recover(); failure != nil {
			if failure == "image: NewPaletted Rectangle has huge or negative dimensions" {
				result = "size"
				return
			}
			if err, ok := failure.(runtime.Error); ok {
				switch {
				case strings.HasPrefix(err.Error(), "runtime error: index out of range"):
					result = "index"
					return
				case strings.Contains(err.Error(), "nil pointer dereference"):
					result = "nil-panic"
					return
				}
			}
			panic(failure)
		}
	}()
	return f()
}

func entryText(c color.Color) string {
	switch c := c.(type) {
	case nil:
		return "nil"
	case color.Gray16:
		return fmt.Sprintf("gray %d", c.Y)
	case color.RGBA64:
		return fmt.Sprintf("rgba %d %d %d %d", c.R, c.G, c.B, c.A)
	default:
		log.Fatalf("unexpected palette color %T", c)
		return ""
	}
}

func paletteView(p color.Palette) string {
	text := make([]string, len(p))
	for i, entry := range p {
		text[i] = entryText(entry)
	}
	return fmt.Sprintf("%t:%s", p == nil, strings.Join(text, ","))
}

func paletteSpec(nilSlice bool, tokens []int) (color.Palette, string) {
	var p color.Palette
	if !nilSlice {
		p = make(color.Palette, len(tokens))
	}
	for i, token := range tokens {
		switch {
		case token < 0:
			p[i] = nil
		case token%2 == 0:
			p[i] = color.Gray16{Y: uint16(token)}
		default:
			p[i] = color.RGBA64{R: uint16(token), G: uint16(65535 - token), B: uint16(token / 2), A: 65535}
		}
	}
	return p, paletteView(p)
}

func assertSharedPalette(got, original color.Palette) {
	if len(got) > 0 && len(original) > 0 && &got[0] != &original[0] {
		log.Fatal("palette no longer aliases the supplied slice")
	}
}

func appendTokens(row *strings.Builder, tokens []int) {
	for _, token := range tokens {
		fmt.Fprintf(row, " %d", token)
	}
}

func main() {
	log.SetFlags(0)
	var inputs strings.Builder
	var rows []string
	var constructors, accesses int
	add := func(row, got, want string) {
		if got != want {
			log.Fatalf("profile %s: Go=%q, want %q", row, got, want)
		}
		fmt.Fprintln(&inputs, row)
		rows = append(rows, want)
	}
	addConstructor := func(r image.Rectangle, nilFlag int, tokens []int) {
		palette, profile := paletteSpec(nilFlag == 1, tokens)
		dx, dy := r.Max.X-r.Min.X, r.Max.Y-r.Min.Y
		want := "size"
		if dx >= 0 && dy >= 0 && (dy == 0 || dx <= math.MaxInt/dy) {
			n := dx * dy
			if n > 4096 {
				log.Fatalf("fixture would allocate %d bytes for %s", n, rectText(r))
			}
			want = fmt.Sprintf("%s | %d %d %d 0 | %s", rectText(r), dx, n, n, profile)
		}
		got := capture(func() string {
			p := image.NewPaletted(r, palette)
			if p.Pix == nil {
				log.Fatal("NewPaletted returned a nil pixel slice")
			}
			assertSharedPalette(p.Palette, palette)
			var fill byte
			for _, b := range p.Pix {
				fill |= b
			}
			return fmt.Sprintf("%s | %d %d %d %d | %s", rectText(p.Rect), p.Stride,
				len(p.Pix), cap(p.Pix), fill, paletteView(p.Palette))
		})

		var row strings.Builder
		fmt.Fprintf(&row, "0 %d %s %d", strconv.IntSize, rectText(r), nilFlag)
		appendTokens(&row, tokens)
		add(row.String(), got, want)
		constructors++
	}
	addAccess := func(r image.Rectangle, at image.Point, stride, nilFlag int, tokens []int, pix []byte) {
		palette, profile := paletteSpec(nilFlag == 1, tokens)
		img := image.Paletted{Pix: pix, Stride: stride, Rect: r, Palette: palette}
		model, ok := img.ColorModel().(color.Palette)
		if !ok {
			log.Fatal("Paletted.ColorModel returned a non-palette")
		}
		assertSharedPalette(model, palette)

		index := capture(func() string { return fmt.Sprint(img.ColorIndexAt(at.X, at.Y)) })
		colorText := capture(func() string { return entryText(img.At(at.X, at.Y)) })
		rgba := capture(func() string {
			c := img.RGBA64At(at.X, at.Y)
			return fmt.Sprintf("%d %d %d %d", c.R, c.G, c.B, c.A)
		})

		offset := (at.Y-r.Min.Y)*stride + at.X - r.Min.X
		inside := at.X >= r.Min.X && at.X < r.Max.X && at.Y >= r.Min.Y && at.Y < r.Max.Y
		invalid := inside && (offset < 0 || offset >= len(pix))
		idx := 0
		if inside && !invalid {
			idx = int(pix[offset])
		}
		wantIndex := strconv.Itoa(idx)
		if invalid {
			wantIndex = "index"
		}
		wantColor, wantRGBA := "nil", "0 0 0 0"
		if len(tokens) > 0 {
			switch {
			case invalid || idx >= len(tokens):
				wantColor, wantRGBA = "index", "index"
			case tokens[idx] < 0:
				wantRGBA = "nil-panic"
			default:
				token := tokens[idx]
				if token%2 == 0 {
					wantColor = fmt.Sprintf("gray %d", token)
					wantRGBA = fmt.Sprintf("%d %d %d 65535", token, token, token)
				} else {
					wantRGBA = fmt.Sprintf("%d %d %d 65535", token, 65535-token, token/2)
					wantColor = "rgba " + wantRGBA
				}
			}
		}

		var row strings.Builder
		fmt.Fprintf(&row, "1 %d %s %d %d %d %d %d", strconv.IntSize, rectText(r), stride, at.X, at.Y, nilFlag, len(tokens))
		appendTokens(&row, tokens)
		for _, b := range pix {
			fmt.Fprintf(&row, " %d", b)
		}
		got := fmt.Sprintf("%s | %s | %d | %s | %s | %s", rectText(img.Bounds()), paletteView(model),
			img.PixOffset(at.X, at.Y), index, colorText, rgba)
		want := fmt.Sprintf("%s | %s | %d | %s | %s | %s", rectText(r), profile, offset, wantIndex, wantColor, wantRGBA)
		add(row.String(), got, want)
		accesses++
	}

	for _, x := range []int{math.MinInt, math.MaxInt, -1, 0, 1, 9} {
		for _, y := range []int{-1, 0, 1, 3} {
			if x == math.MaxInt && y == 1 {
				continue
			}
			addConstructor(image.Rectangle{Max: image.Pt(x, y)}, 1, nil)
		}
	}
	for _, tokens := range [][]int{nil, {-1}, {0}, {1, -1, 2}} {
		for _, stride := range []int{math.MinInt, -1, 0, 1, 9, math.MaxInt} {
			for _, x := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
				for _, length := range []int{0, 1, 3} {
					addAccess(image.Rect(-1, 0, 2, 2), image.Pt(x, 1), stride, 0, tokens, []byte{2, 255, 1}[:length])
				}
			}
		}
	}
	full := make([]int, 256)
	for i := range full {
		full[i] = i
	}
	addAccess(image.Rect(0, 0, 1, 1), image.Point{}, 1, 0, full, []byte{255})
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		for i := range 16800 {
			var tokens []int
			nilFlag := i % 2
			if i%6 > 1 {
				tokens = make([]int, random.IntN(10)+1)
				nilFlag = 0
				for j := range tokens {
					tokens[j] = random.IntN(65536)
					if random.IntN(8) == 0 {
						tokens[j] = -1
					}
				}
			}
			base := image.Pt(int(random.Uint64()), int(random.Uint64()))
			dx, dy := random.IntN(21)-4, random.IntN(21)-4
			if i%6 == 0 {
				dx, dy = int(random.Uint64()), 0
			} else if i%6 == 1 {
				dx, dy = 0, int(random.Uint64())
			}
			addConstructor(image.Rectangle{Min: base, Max: base.Add(image.Pt(dx, dy))}, nilFlag, tokens)

			r := image.Rectangle{Min: base, Max: base.Add(image.Pt(random.IntN(5), random.IntN(5)))}
			at := base.Add(image.Pt(random.IntN(8)-2, random.IntN(8)-2))
			stride := random.IntN(13) - 3
			if i%6 == 1 {
				at = image.Pt(int(random.Uint64()), int(random.Uint64()))
				stride = int(random.Uint64())
			}
			backing := make([]byte, random.IntN(25))
			for j := range backing {
				backing[j] = byte(random.IntN(13))
			}
			addAccess(r, at, stride, nilFlag, tokens, backing[:random.IntN(len(backing)+1)])
		}
	}
	for i, got := range check.LeanRows("godiff-image-paletted-access", len(rows), strings.NewReader(inputs.String())) {
		if want := rows[i]; got != want {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d NewPaletted cases and %d per Paletted accessor matched in Go and Lean\n", constructors, accesses)
}
