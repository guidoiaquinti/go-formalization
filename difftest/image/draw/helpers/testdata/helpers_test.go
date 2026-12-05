package draw

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

type helperImage struct{ rect image.Rectangle }

func (im helperImage) Bounds() image.Rectangle { return im.rect }
func (helperImage) ColorModel() color.Model    { return color.RGBAModel }
func (helperImage) At(int, int) color.Color    { return color.RGBA{} }
func (helperImage) Set(int, int, color.Color)  {}

type incomparableHelperImage struct {
	helperImage
	marker []byte
}

func helperIntersect(a, b image.Rectangle) image.Rectangle {
	x, y := max(a.Min.X, b.Min.X), max(a.Min.Y, b.Min.Y)
	u, v := min(a.Max.X, b.Max.X), min(a.Max.Y, b.Max.Y)
	if x >= u || y >= v {
		return image.Rectangle{}
	}
	return image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(u, v)}
}

func helperTranslate(r image.Rectangle, dx, dy int) image.Rectangle {
	return image.Rectangle{Min: image.Pt(r.Min.X+dx, r.Min.Y+dy), Max: image.Pt(r.Max.X+dx, r.Max.Y+dy)}
}

func helperRectText(r image.Rectangle) string {
	return fmt.Sprintf("%d,%d,%d,%d", r.Min.X, r.Min.Y, r.Max.X, r.Max.Y)
}

func exerciseClip(t *testing.T, rows *strings.Builder, mode int, r, dst, src, mask image.Rectangle, sp, mp image.Point) {
	t.Helper()
	var im image.Image
	var origin *image.Point
	if mode == 2 {
		im = helperImage{mask}
	}
	if mode != 0 {
		origin = &mp
	}
	want := helperIntersect(helperIntersect(r, dst), helperTranslate(src, r.Min.X-sp.X, r.Min.Y-sp.Y))
	if im != nil {
		want = helperIntersect(want, helperTranslate(mask, r.Min.X-mp.X, r.Min.Y-mp.Y))
	}
	dx, dy := want.Min.X-r.Min.X, want.Min.Y-r.Min.Y
	wantSP, wantMP := image.Pt(sp.X+dx, sp.Y+dy), image.Pt(mp.X+dx, mp.Y+dy)
	fmt.Fprintf(rows, "3 %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d %d|",
		strconv.IntSize, mode, r.Min.X, r.Min.Y, r.Max.X, r.Max.Y, dst.Min.X, dst.Min.Y, dst.Max.X, dst.Max.Y,
		src.Min.X, src.Min.Y, src.Max.X, src.Max.Y, sp.X, sp.Y, mask.Min.X, mask.Min.Y, mask.Max.X, mask.Max.Y, mp.X, mp.Y)
	clip(helperImage{dst}, &r, helperImage{src}, &sp, im, origin)
	if r != want || sp != wantSP || (mode != 0 && mp != wantMP) {
		t.Fatalf("clip got %v %v %v, want %v %v %v", r, sp, mp, want, wantSP, wantMP)
	}
	maskPoint := "-"
	if mode != 0 {
		maskPoint = fmt.Sprintf("%d,%d", mp.X, mp.Y)
	}
	fmt.Fprintf(rows, "%s %d,%d %s\n", helperRectText(r), sp.X, sp.Y, maskPoint)
}

func exerciseBackward(t *testing.T, rows *strings.Builder, mode int, r image.Rectangle, sp image.Point) {
	t.Helper()
	first, second := image.Image(helperImage{r}), image.Image(helperImage{image.Rectangle{Max: image.Pt(1, 1)}})
	if first == second {
		second = helperImage{}
	}
	if mode == 1 {
		second = first
	}
	if mode == 2 {
		first = incomparableHelperImage{helperImage{r}, nil}
		second = incomparableHelperImage{helperImage{r}, []byte{1}}
	}
	got, panicValue := func() (got bool, panicValue any) {
		defer func() { panicValue = recover() }()
		got = processBackward(first, r, second, sp)
		return
	}()
	outcome := strconv.FormatBool(got)
	if mode == 2 {
		if panicValue == nil || !strings.Contains(fmt.Sprint(panicValue), "comparing uncomparable type") {
			t.Fatalf("processBackward incomparable panic = %v", panicValue)
		}
		outcome = "incomparable"
	} else {
		shifted := helperTranslate(r, sp.X-r.Min.X, sp.Y-r.Min.Y)
		before := sp.Y < r.Min.Y || (sp.Y == r.Min.Y && sp.X < r.Min.X)
		want := mode == 1 && before && helperIntersect(r, shifted) != (image.Rectangle{})
		if panicValue != nil || got != want {
			t.Fatalf("processBackward got %t, panic %v, want %t", got, panicValue, want)
		}
	}
	fmt.Fprintf(rows, "2 %d %d %d %d %d %d %d %d|%s\n", strconv.IntSize, mode, r.Min.X, r.Min.Y, r.Max.X, r.Max.Y, sp.X, sp.Y, outcome)
}

func TestGoLeanDrawHelpers(t *testing.T) {
	var rows strings.Builder
	var counts [4]int
	addClamp := func(value int32) {
		got := clamp(value)
		want := min(max(value, 0), 65535)
		if got != want {
			t.Fatalf("clamp(%d)=%d want %d", value, got, want)
		}
		fmt.Fprintf(&rows, "0 %d|%d\n", value, got)
		counts[0]++
	}
	addSq := func(x, y int32) {
		got := sqDiff(x, y)
		d := int64(x) - int64(y)
		if d < 0 {
			d = -d
		}
		want := uint32(uint64(d)*uint64(d)) >> 2
		if got != want {
			t.Fatalf("sqDiff(%d,%d)=%d want %d", x, y, got, want)
		}
		fmt.Fprintf(&rows, "1 %d %d|%d\n", x, y, got)
		counts[1]++
	}
	addBackward := func(mode int, r image.Rectangle, sp image.Point) {
		exerciseBackward(t, &rows, mode, r, sp)
		counts[2]++
	}
	addClip := func(mode int, r, dst, src, mask image.Rectangle, sp, mp image.Point) {
		exerciseClip(t, &rows, mode, r, dst, src, mask, sp, mp)
		counts[3]++
	}
	edges := []int32{math.MinInt32, -65536, -2, -1, 0, 1, 2, 65534, 65535, 65536, math.MaxInt32}
	for _, x := range edges {
		addClamp(x)
		for _, y := range edges {
			addSq(x, y)
		}
	}
	rects := []image.Rectangle{{}, image.Rect(-2, -2, 2, 2), image.Rect(0, 0, 1, 1), image.Rect(0, 0, 3, 3),
		image.Rect(3, 3, 4, 4), {Min: image.Pt(2, 2), Max: image.Pt(-1, -1)},
		image.Rect(math.MinInt, math.MinInt, math.MinInt+4, math.MinInt+4),
		image.Rect(math.MaxInt-4, math.MaxInt-4, math.MaxInt, math.MaxInt)}
	points := []image.Point{{}, image.Pt(-1, 0), image.Pt(1, -1), image.Pt(2, 2), image.Pt(math.MinInt, math.MaxInt)}
	for _, r := range rects {
		for _, p := range points {
			for mode := range 3 {
				addBackward(mode, r, p)
				for i, dst := range rects {
					addClip(mode, r, dst, rects[(i+2)%len(rects)], rects[(i+3)%len(rects)], p, points[(i+1)%len(points)])
				}
			}
		}
	}
	t.Logf("boundary profiles in clamp, sqDiff, processBackward, clip order: %v", counts)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		pt := func() image.Point { return image.Pt(rng.IntN(21)-10, rng.IntN(21)-10) }
		rect := func() image.Rectangle {
			p, q := pt(), pt()
			if rng.IntN(5) == 0 {
				return image.Rectangle{Min: p, Max: q}
			}
			return image.Rect(p.X, p.Y, q.X, q.Y)
		}
		for i := range 17_000 {
			x, y := int32(rng.Uint32()), int32(rng.Uint32())
			if i%2 == 0 {
				x, y = int32(rng.IntN(65536)), int32(rng.IntN(65536))
			}
			addClamp(x)
			addSq(x, y)
			addBackward(rng.IntN(2), rect(), pt())
			addClip(rng.IntN(3), rect(), rect(), rect(), rect(), pt(), pt())
		}
	}
	t.Logf("all profiles: %v", counts)
	if err := os.WriteFile(os.Getenv("GOLEAN_DRAW_HELPERS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
