package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var ratioNames = [...]string{"444", "422", "420", "440", "411", "410"}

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
			if failure == "image: NewYCbCr Rectangle has huge or negative dimensions" {
				result = "size"
				return
			}
			if err, ok := failure.(runtime.Error); ok && strings.HasPrefix(err.Error(), "runtime error: index out of range") {
				result = "index"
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
	total := new(big.Int).Add(luma, new(big.Int).Lsh(chroma, 1))
	if total.Cmp(big.NewInt(math.MaxInt)) > 0 {
		return "size"
	}
	if total.Int64() > 4096 {
		log.Fatalf("fixture would allocate %s bytes for %s ratio %d", total, rectangleText(r), ratio)
	}
	return fmt.Sprintf("%s | %d %d %d | %s %s %s %s %s %s 0",
		rectangleText(r), ratio, d[0], d[2], luma, luma, chroma, chroma, chroma, chroma)
}

func construct(r image.Rectangle, ratio int) string {
	return capture(func() string {
		p := image.NewYCbCr(r, image.YCbCrSubsampleRatio(ratio))
		var fill byte
		for _, plane := range [][]byte{p.Y, p.Cb, p.Cr} {
			if plane == nil {
				log.Fatal("NewYCbCr returned a nil plane")
			}
			for _, b := range plane {
				fill |= b
			}
		}
		return fmt.Sprintf("%s | %d %d %d | %d %d %d %d %d %d %d", rectangleText(p.Rect),
			p.SubsampleRatio, p.YStride, p.CStride, len(p.Y), cap(p.Y), len(p.Cb), cap(p.Cb), len(p.Cr), cap(p.Cr), fill)
	})
}

func pixelText(c color.YCbCr) string {
	return fmt.Sprintf("%d %d %d", c.Y, c.Cb, c.Cr)
}

func accessSpec(p *image.YCbCr, at image.Point) string {
	r := p.Rect
	ratio := int(p.SubsampleRatio)
	name := "Unknown"
	if ratio >= 0 && ratio < len(ratioNames) {
		name = ratioNames[ratio]
	}
	sx, sy := factors(ratio)
	yi := (at.Y-r.Min.Y)*p.YStride + (at.X - r.Min.X)
	ci := (at.Y/sy-r.Min.Y/sy)*p.CStride + (at.X/sx - r.Min.X/sx)
	raw, selected, wide := "index", "index", "index"
	inside := r.Min.X <= at.X && at.X < r.Max.X && r.Min.Y <= at.Y && at.Y < r.Max.Y
	fits := yi >= 0 && yi < len(p.Y) && ci >= 0 && ci < len(p.Cb) && ci < len(p.Cr)
	if !inside || fits {
		var ink color.YCbCr
		if inside {
			ink = color.YCbCr{Y: p.Y[yi], Cb: p.Cb[ci], Cr: p.Cr[ci]}
		}
		raw = pixelText(ink)
		selected = "YCbCr " + raw
		y := int(ink.Y) * 65793
		u, v := int(ink.Cb)-128, int(ink.Cr)-128
		clamp := func(x int) int { return min(65535, max(0, x>>8)) }
		wide = fmt.Sprintf("%d %d %d 65535", clamp(y+91881*v), clamp(y-22554*u-46802*v), clamp(y+116130*u))
	}
	return fmt.Sprintf("YCbCrSubsampleRatio%s | %s | YCbCr | %d %d | %s | %s | %s",
		name, rectangleText(r), yi, ci, raw, selected, wide)
}

func access(p *image.YCbCr, at image.Point) string {
	if p.ColorModel() != color.YCbCrModel {
		log.Fatal("wrong YCbCr color model identity")
	}
	raw := capture(func() string { return pixelText(p.YCbCrAt(at.X, at.Y)) })
	selected := capture(func() string {
		c, ok := p.At(at.X, at.Y).(color.YCbCr)
		if !ok {
			log.Fatal("YCbCr.At returned a non-YCbCr color")
		}
		return "YCbCr " + pixelText(c)
	})
	wide := capture(func() string {
		c := p.RGBA64At(at.X, at.Y)
		return fmt.Sprintf("%d %d %d %d", c.R, c.G, c.B, c.A)
	})
	return fmt.Sprintf("%s | %s | YCbCr | %d %d | %s | %s | %s",
		p.SubsampleRatio.String(), rectangleText(p.Bounds()), p.YOffset(at.X, at.Y), p.COffset(at.X, at.Y), raw, selected, wide)
}

func compareSizes(profiles string) error {
	dir, err := os.MkdirTemp("", "golean-image-ycbcr-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "profiles")
	if err := os.WriteFile(path, []byte(profiles), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_IMAGE_YCBCR_SIZE_INPUT", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_IMAGE_YCBCR_SIZE_INPUT")
	return check.TestInPackage("image", "TestGoLeanYCbCrSize", "difftest/image/ycbcr-access/testdata/size_test.go")
}

func main() {
	log.SetFlags(0)
	var inputs, sizeProfiles strings.Builder
	var rows []string
	var sizes, constructors, accessors int
	add := func(row, got, want string) {
		if got != want {
			log.Fatalf("profile %s: Go=%q, want %q", row, got, want)
		}
		fmt.Fprintln(&inputs, row)
		rows = append(rows, want)
	}
	addSize := func(r image.Rectangle, ratio int) {
		d := dimensions(r, ratio)
		profile := fmt.Sprintf("%d %s", ratio, rectangleText(r))
		want := fmt.Sprintf("%d %d %d %d", d[0], d[1], d[2], d[3])
		fmt.Fprintf(&sizeProfiles, "%s %s\n", profile, want)
		add(fmt.Sprintf("0 %d %s", strconv.IntSize, profile), want, want)
		sizes++
	}
	addConstructor := func(r image.Rectangle, ratio int) {
		want := constructorSpec(r, ratio)
		add(fmt.Sprintf("1 %d %d %s", strconv.IntSize, ratio, rectangleText(r)), construct(r, ratio), want)
		constructors++
	}
	addAccess := func(r image.Rectangle, ratio int, at image.Point, yStride, cStride int, y, cb, cr []byte) {
		p := &image.YCbCr{Rect: r, SubsampleRatio: image.YCbCrSubsampleRatio(ratio),
			YStride: yStride, CStride: cStride, Y: y, Cb: cb, Cr: cr}
		var row strings.Builder
		fmt.Fprintf(&row, "2 %d %d %s %d %d %d %d %d %d", strconv.IntSize, ratio, rectangleText(r),
			yStride, cStride, at.X, at.Y, len(y), len(cb))
		for _, plane := range [][]byte{y, cb, cr} {
			for _, b := range plane {
				fmt.Fprintf(&row, " %d", b)
			}
		}
		add(row.String(), access(p, at), accessSpec(p, at))
		accessors++
	}
	for _, ratio := range []int{math.MinInt, -1, 0, 1, 2, 3, 4, 5, 6, math.MaxInt} {
		for _, x := range []int{math.MinInt, -4, -1, 0, 1, 4, math.MaxInt} {
			for _, y := range []int{math.MinInt, -3, 0, 3, math.MaxInt} {
				addSize(image.Rectangle{Min: image.Pt(x, 0), Max: image.Pt(y, x)}, ratio)
				plane := []byte{0, 16, 128, 235, 255}
				addAccess(image.Rect(-5, -5, 5, 5), ratio, image.Pt(x, y), 5, 3, plane, plane[1:], plane[:3])
			}
		}
		addConstructor(image.Rect(-1, 0, 0, 1), ratio)
		addConstructor(image.Rect(0, 0, math.MaxInt, math.MaxInt), ratio)
		addConstructor(image.Rectangle{Min: image.Pt(2, 3), Max: image.Pt(0, 1)}, ratio)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, uint64(strconv.IntSize)))
		point := func() image.Point { return image.Pt(int(random.Uint64()), int(random.Uint64())) }
		bytes := func() []byte {
			backing := make([]byte, random.IntN(33))
			for j := range backing {
				backing[j] = byte(random.Uint32())
			}
			return backing[:random.IntN(len(backing)+1)]
		}
		for i := range 16800 {
			ratio := i%9 - 1
			addSize(image.Rectangle{Min: point(), Max: point()}, ratio)
			origin := image.Pt(random.IntN(41)-20, random.IntN(41)-20)
			r := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(random.IntN(17)-2, random.IntN(17)-2))}
			addConstructor(r, ratio)
			at := origin.Add(image.Pt(random.IntN(13)-3, random.IntN(13)-3))
			yStride, cStride := random.IntN(18)-3, random.IntN(12)-2
			if i%6 == 0 {
				at, yStride, cStride = point(), int(random.Uint64()), int(random.Uint64())
			}
			addAccess(r, ratio, at, yStride, cStride, bytes(), bytes(), bytes())
		}
	}
	if err := compareSizes(sizeProfiles.String()); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-image-ycbcr-access", len(rows), strings.NewReader(inputs.String())) {
		if want := rows[i]; got != want {
			log.Fatalf("profile %d: Lean=%q, want %q", i, got, want)
		}
	}
	fmt.Printf("%d size cases, %d constructor cases, and %d per YCbCr accessor matched in Go and Lean\n", sizes, constructors, accessors)
}
