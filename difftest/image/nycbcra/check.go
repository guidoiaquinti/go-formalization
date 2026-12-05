package main

import (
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

func factors(ratio int) (int, int) {
	switch ratio {
	case 1:
		return 2, 1
	case 2:
		return 2, 2
	case 3:
		return 1, 2
	case 4:
		return 4, 1
	case 5:
		return 4, 2
	default:
		return 1, 1
	}
}

func dimensions(r image.Rectangle, ratio int) [4]int {
	sx, sy := factors(ratio)
	return [4]int{r.Max.X - r.Min.X, r.Max.Y - r.Min.Y,
		(r.Max.X+sx-1)/sx - r.Min.X/sx, (r.Max.Y+sy-1)/sy - r.Min.Y/sy}
}

func rectangleText(r image.Rectangle) string {
	return fmt.Sprintf("%d %d %d %d", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
}

func capture(f func() string) (result string) {
	defer func() {
		if failure := recover(); failure != nil {
			if failure == "image: NewNYCbCrA Rectangle has huge or negative dimension" {
				result = "size"
				return
			}
			if err, ok := failure.(runtime.Error); ok && strings.Contains(err.Error(), "out of range") {
				result = "bounds"
				return
			}
			panic(failure)
		}
	}()
	return f()
}

func constructorSpec(r image.Rectangle, ratio int) string {
	d := dimensions(r, ratio)
	for _, x := range d {
		if x < 0 {
			return "size"
		}
	}
	product := func(x, y int) *big.Int {
		return new(big.Int).Mul(big.NewInt(int64(x)), big.NewInt(int64(y)))
	}
	luma, chroma := product(d[0], d[1]), product(d[2], d[3])
	total := new(big.Int).Add(new(big.Int).Lsh(luma, 1), new(big.Int).Lsh(chroma, 1))
	if total.Cmp(big.NewInt(math.MaxInt)) > 0 {
		return "size"
	}
	if total.Int64() > 4096 {
		log.Fatalf("fixture would allocate %s bytes for %s ratio %d", total, rectangleText(r), ratio)
	}
	return fmt.Sprintf("%s %d %d %d %d | %s %s %s %s %s %s %s %s 0",
		rectangleText(r), ratio, d[0], d[2], d[0], luma, luma, chroma, chroma, chroma, chroma, luma, luma)
}

func construct(r image.Rectangle, ratio int) string {
	return capture(func() string {
		p := image.NewNYCbCrA(r, image.YCbCrSubsampleRatio(ratio))
		var fill byte
		for _, plane := range [][]byte{p.Y, p.Cb, p.Cr, p.A} {
			if plane == nil {
				log.Fatal("NewNYCbCrA returned a nil plane")
			}
			for _, b := range plane {
				fill |= b
			}
		}
		return fmt.Sprintf("%s %d %d %d %d | %d %d %d %d %d %d %d %d %d", rectangleText(p.Rect),
			p.SubsampleRatio, p.YStride, p.CStride, p.AStride, len(p.Y), cap(p.Y), len(p.Cb), cap(p.Cb), len(p.Cr), cap(p.Cr), len(p.A), cap(p.A), fill)
	})
}

func offsets(p *image.NYCbCrA, at image.Point) (int, int, int) {
	r := p.Rect
	sx, sy := factors(int(p.SubsampleRatio))
	dx, dy := at.X-r.Min.X, at.Y-r.Min.Y
	return dy*p.YStride + dx, (at.Y/sy-r.Min.Y/sy)*p.CStride + (at.X/sx - r.Min.X/sx), dy*p.AStride + dx
}

func pixelText(c color.NYCbCrA) string {
	return fmt.Sprintf("%d %d %d %d", c.Y, c.Cb, c.Cr, c.A)
}

func accesses(p *image.NYCbCrA, at image.Point) (string, string) {
	if p.ColorModel() != color.NYCbCrAModel {
		log.Fatal("wrong NYCbCrA color model identity")
	}
	raw := capture(func() string { return pixelText(p.NYCbCrAAt(at.X, at.Y)) })
	selected := capture(func() string {
		c, ok := p.At(at.X, at.Y).(color.NYCbCrA)
		if !ok {
			log.Fatal("NYCbCrA.At returned a non-NYCbCrA color")
		}
		return "NYCbCrA " + pixelText(c)
	})
	rgba := capture(func() string {
		c := p.RGBA64At(at.X, at.Y)
		return fmt.Sprintf("%d %d %d %d", c.R, c.G, c.B, c.A)
	})
	yi, ci, ai := offsets(p, at)
	r := p.Rect
	inside := r.Min.X <= at.X && at.X < r.Max.X && r.Min.Y <= at.Y && at.Y < r.Max.Y
	fits := yi >= 0 && yi < len(p.Y) && ci >= 0 && ci < len(p.Cb) && ci < len(p.Cr) && ai >= 0 && ai < len(p.A)
	wantRaw, wantSelected, wantRGBA := "bounds", "bounds", "bounds"
	if !inside || fits {
		var ink color.NYCbCrA
		if inside {
			ink = color.NYCbCrA{YCbCr: color.YCbCr{Y: p.Y[yi], Cb: p.Cb[ci], Cr: p.Cr[ci]}, A: p.A[ai]}
		}
		wantRaw = pixelText(ink)
		wantSelected = "NYCbCrA " + wantRaw
		y := int(ink.Y) * 65793
		u, v := int(ink.Cb)-128, int(ink.Cr)-128
		scale := func(x int) int { return min(65535, max(0, x>>8)) * int(ink.A) / 255 }
		wantRGBA = fmt.Sprintf("%d %d %d %d", scale(y+91881*v), scale(y-22554*u-46802*v), scale(y+116130*u), 257*int(ink.A))
	}
	line := func(offset int, raw, selected, wide string) string {
		return fmt.Sprintf("NYCbCrA | %d | %s | %s | %s", offset, raw, selected, wide)
	}
	return line(p.AOffset(at.X, at.Y), raw, selected, rgba), line(ai, wantRaw, wantSelected, wantRGBA)
}

func subText(r image.Rectangle, ratio image.YCbCrSubsampleRatio, y, c, a int, planes [][]byte) string {
	var result strings.Builder
	fmt.Fprintf(&result, "%s %d %d %d", rectangleText(r), ratio, y, c)
	if len(planes) == 4 {
		fmt.Fprintf(&result, " %d", a)
	}
	for _, plane := range planes {
		fmt.Fprintf(&result, " %d %d", len(plane), cap(plane))
	}
	return result.String()
}

func subImages(p *image.NYCbCrA, clip image.Rectangle) (string, string, string, string) {
	r := image.Rectangle{
		Min: image.Pt(max(clip.Min.X, p.Rect.Min.X), max(clip.Min.Y, p.Rect.Min.Y)),
		Max: image.Pt(min(clip.Max.X, p.Rect.Max.X), min(clip.Max.Y, p.Rect.Max.Y)),
	}
	empty := r.Min.X >= r.Max.X || r.Min.Y >= r.Max.Y
	emptyText := fmt.Sprintf("empty %d", p.SubsampleRatio)
	yi, ci, ai := offsets(p, r.Min)
	originals := [][]byte{p.Y, p.Cb, p.Cr, p.A}
	starts := []int{yi, ci, ci, ai}
	expected := func(n int) string {
		if empty {
			return emptyText
		}
		planes := make([][]byte, n)
		for i, start := range starts[:n] {
			if start < 0 || start > len(originals[i]) {
				return "bounds"
			}
			planes[i] = originals[i][start:]
		}
		return subText(r, p.SubsampleRatio, p.YStride, p.CStride, p.AStride, planes)
	}
	observed := func(plane *image.YCbCr, astride int, planes [][]byte) string {
		if plane.Rect == (image.Rectangle{}) && plane.YStride == 0 && plane.CStride == 0 && astride == 0 {
			allNil := true
			for _, b := range planes {
				allNil = allNil && b == nil
			}
			if allNil {
				return fmt.Sprintf("empty %d", plane.SubsampleRatio)
			}
		}
		for i, data := range planes {
			start := starts[i]
			if cap(data) > 0 && start >= 0 && start < cap(originals[i]) &&
				&data[:cap(data)][0] != &originals[i][:cap(originals[i])][start] {
				log.Fatalf("subimage detached plane %d", i)
			}
		}
		return subText(plane.Rect, plane.SubsampleRatio, plane.YStride, plane.CStride, astride, planes)
	}
	y := capture(func() string {
		q, ok := p.YCbCr.SubImage(clip).(*image.YCbCr)
		if !ok {
			log.Fatal("wrong YCbCr SubImage type")
		}
		return observed(q, 0, [][]byte{q.Y, q.Cb, q.Cr})
	})
	a := capture(func() string {
		q, ok := p.SubImage(clip).(*image.NYCbCrA)
		if !ok {
			log.Fatal("wrong NYCbCrA SubImage type")
		}
		return observed(&q.YCbCr, q.AStride, [][]byte{q.Y, q.Cb, q.Cr, q.A})
	})
	return y, a, expected(3), expected(4)
}

func opaqueSpec(p *image.NYCbCrA) string {
	r := p.Rect
	if r.Min.X >= r.Max.X || r.Min.Y >= r.Max.Y {
		return "true"
	}
	backing := p.A[:cap(p.A)]
	columns, rows := r.Max.X-r.Min.X, r.Max.Y-r.Min.Y
	for row := range rows {
		start := row * p.AStride
		end := start + columns
		if start < 0 || end < start || end > len(backing) {
			return "bounds"
		}
		for _, alpha := range backing[start:end] {
			if alpha != 255 {
				return "false"
			}
		}
	}
	return "true"
}

func main() {
	log.SetFlags(0)
	var inputs strings.Builder
	var rows []string
	var constructors, accessors int
	var nilYCbCr *image.YCbCr
	if !nilYCbCr.Opaque() {
		log.Fatal("nil YCbCr receiver returned nonopaque")
	}
	fmt.Fprintln(&inputs, 0)
	rows = append(rows, "true")
	add := func(row, got, want string) {
		if got != want {
			log.Fatalf("profile %s: Go=%q, want %q", row, got, want)
		}
		fmt.Fprintln(&inputs, row)
		rows = append(rows, want)
	}
	addConstructor := func(r image.Rectangle, ratio int) {
		want := constructorSpec(r, ratio)
		add(fmt.Sprintf("1 %d %d %s", strconv.IntSize, ratio, rectangleText(r)), construct(r, ratio), want)
		constructors++
	}
	addAccess := func(r image.Rectangle, ratio int, clip image.Rectangle, yStride, cStride, aStride int, y, cb, cr, a []byte) {
		p := &image.NYCbCrA{YCbCr: image.YCbCr{Rect: r, SubsampleRatio: image.YCbCrSubsampleRatio(ratio),
			YStride: yStride, CStride: cStride, Y: y, Cb: cb, Cr: cr}, A: a, AStride: aStride}
		var row strings.Builder
		fmt.Fprintf(&row, "2 %d %d %s %d %d %d %s %d %d %d %d %d", strconv.IntSize, ratio, rectangleText(r),
			yStride, cStride, aStride, rectangleText(clip), len(y), len(cb), len(cr), len(a), cap(a))
		for _, plane := range [][]byte{y, cb, cr, a[:cap(a)]} {
			for _, b := range plane {
				fmt.Fprintf(&row, " %d", b)
			}
		}
		got, want := accesses(p, clip.Min)
		gotY, gotA, wantY, wantA := subImages(p, clip)
		gotAll := fmt.Sprintf("%s | %s | %s | %t | %s", got, gotY, gotA, p.YCbCr.Opaque(),
			capture(func() string { return strconv.FormatBool(p.Opaque()) }))
		wantAll := fmt.Sprintf("%s | %s | %s | true | %s", want, wantY, wantA, opaqueSpec(p))
		add(row.String(), gotAll, wantAll)
		accessors++
	}
	for _, ratio := range []int{math.MinInt, -1, 0, 1, 2, 3, 4, 5, 6, math.MaxInt} {
		for _, x := range []int{math.MinInt, -4, -1, 0, 1, 4, math.MaxInt} {
			for _, y := range []int{math.MinInt, -3, 0, 3, math.MaxInt} {
				plane := []byte{0, 16, 128, 235, 255}
				clip := image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(2, 2)}
				addAccess(image.Rect(-5, -5, 5, 5), ratio, clip, 5, 3, 1, plane, plane[1:4:4], plane[:3:3], plane[:0])
			}
		}
		addConstructor(image.Rect(-1, 0, 0, 1), ratio)
		addConstructor(image.Rect(0, 0, math.MaxInt, math.MaxInt), ratio)
		addConstructor(image.Rectangle{Min: image.Pt(2, 3), Max: image.Pt(0, 1)}, ratio)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		bytes := func(opaque bool) []byte {
			backing := make([]byte, random.IntN(33))
			for j := range backing {
				backing[j] = byte(random.Uint32())
				if opaque {
					backing[j] = 255
				}
			}
			n := random.IntN(len(backing) + 1)
			return backing[:n]
		}
		for i := range 16800 {
			ratio := i%9 - 1
			origin := image.Pt(random.IntN(41)-20, random.IntN(41)-20)
			r := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(random.IntN(17)-2, random.IntN(17)-2))}
			addConstructor(r, ratio)
			at := origin.Add(image.Pt(random.IntN(13)-3, random.IntN(13)-3))
			yStride, cStride, aStride := random.IntN(18)-3, random.IntN(12)-2, random.IntN(18)-3
			if i%6 == 0 {
				at = image.Pt(int(random.Uint64()), int(random.Uint64()))
				yStride, cStride = int(random.Uint64()), int(random.Uint64())
			}
			clip := image.Rectangle{Min: at, Max: at.Add(image.Pt(random.IntN(12)-2, random.IntN(12)-2))}
			y, cb, cr, a := bytes(false), bytes(false), bytes(false), bytes(i%4 == 0)
			addAccess(r, ratio, clip, yStride, cStride, aStride, y[:len(y):len(y)], cb[:len(cb):len(cb)], cr[:len(cr):len(cr)], a)
		}
	}
	for i, got := range check.LeanRows("godiff-image-nycbcra", len(rows), strings.NewReader(inputs.String())) {
		if want := rows[i]; got != want {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d NewNYCbCrA cases, %d per method, and a nil YCbCr.Opaque case matched in Go and Lean\n", constructors, accessors)
}
