package tar

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func wireHeaderMethod(s string) string {
	out := make([]string, len(s))
	for i, b := range []byte(s) {
		out[i] = strconv.Itoa(int(b))
	}
	return strings.Join(out, ".")
}

func TestGoLeanTarHeaderMethods(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_HEADER_METHODS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	names := []string{"", "/", "//", "//hello///world//", "a/..", "/a/..", "/../x/..", "../x/../..", "one/two/.",
		"a/../b", "./.", "../../file", "foo\\bar", "space name", "../.."}
	reasons := []string{"", "name is too long", "mode cannot fit", "detail; and detail", "trailing punctuation:"}
	flags := []byte{TypeReg, TypeLink, TypeSymlink, TypeChar, TypeBlock, TypeDir, TypeFifo, TypeGNUSparse, 255}
	add := func(mode, size, secs int64, nanos int, offset int, zero bool, name string, flag byte, codes []int) {
		t.Helper()
		var modified time.Time
		if !zero {
			modified = time.Unix(secs, int64(nanos)).In(time.FixedZone("fixture", offset))
		}
		h := &Header{Name: name, Mode: mode, Typeflag: flag, Size: size, ModTime: modified}
		fi := headerFileInfo{h: h}
		isDir, mtime, m, n, z, text := fi.IsDir(), fi.ModTime(), fi.Mode(), fi.Name(), fi.Size(), fi.String()
		if mtime != modified {
			t.Fatal("ModTime did not preserve the time value")
		}
		clock := "zero"
		if !mtime.IsZero() {
			_, off := mtime.Zone()
			clock = fmt.Sprintf("%d:%d:%d", mtime.Unix(), mtime.Nanosecond(), off)
		}
		identity := 0
		if fi.Sys() == h {
			identity = 1
			aliased := fi.Sys().(*Header)
			aliased.Size = 17
			if fi.Size() != 17 || h.Size != 17 {
				t.Fatal("Sys did not expose a live header alias")
			}
			aliased.Size = size
		}
		var he headerError
		for _, c := range codes {
			he = append(he, reasons[c])
		}
		zeroCode := 0
		if zero {
			zeroCode = 1
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d", mode, flag, size, secs, nanos, offset, zeroCode, len(name))
		for _, b := range []byte(name) {
			fmt.Fprintf(out, " %d", b)
		}
		for _, c := range codes {
			fmt.Fprintf(out, " %d", c)
		}
		fmt.Fprintf(out, "\t%t|%s|%d|%s|%d|%s|%d|%s\n", isDir, clock, m, wireHeaderMethod(n), z, wireHeaderMethod(text), identity, wireHeaderMethod(he.Error()))
	}
	modes := []int64{0, 07777, 040000 | 0755, 010000 | 0751, 0120000 | 0640, 060000 | 0660, 020000 | 0740, 0140000 | 0700, -1,
		math.MinInt64, math.MaxInt64, (1 << 40) | 040000 | 0600, -1<<32 | 040000 | 0700}
	sizes := []int64{0, 1, -1, math.MinInt64, math.MaxInt64}
	for i, mode := range modes {
		for j, flag := range flags {
			for k, name := range names {
				add(mode, sizes[(i+j+k)%len(sizes)], -60000+int64(k*8000), k, 0, k%4 == 0, name, flag, []int{0, i % 5, 0, j % 5})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			mode := int64(random.Uint64())
			if i%2 == 0 {
				mode = modes[random.IntN(len(modes))]
			}
			var codes []int
			for range random.IntN(10) {
				codes = append(codes, random.IntN(len(reasons)))
			}
			add(mode, int64(random.Uint64()), random.Int64N(160000)-80000, random.IntN(1000000000),
				[]int{-3600, 0, 1800, 3600}[i%4], i%10 == 0, names[random.IntN(len(names))], flags[random.IntN(len(flags))], codes)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
