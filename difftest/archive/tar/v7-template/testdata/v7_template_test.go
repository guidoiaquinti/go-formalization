package tar

import (
	"bufio"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"
)

func templateV7Digest(data []byte) uint64 {
	h := fnv.New64a()
	h.Write(data)
	return h.Sum64()
}

func TestGoLeanTarV7Template(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_V7_TEMPLATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(name, link string, mode, uid, gid, size, seconds, major, minor int, flag byte, marker bool, panicAt int) {
		t.Helper()
		prefix, suffix, ok := splitUSTARPath(name)
		split := "-"
		if ok {
			if prefix+"/"+suffix != name {
				t.Fatal("USTAR splitter returned a different path")
			}
			split = fmt.Sprintf("%d:%d:%d:%d", len(prefix), templateV7Digest([]byte(prefix)),
				len(suffix), templateV7Digest([]byte(suffix)))
		} else if prefix != "" || suffix != "" {
			t.Fatal("failed USTAR split returned nonempty parts")
		}

		writer := new(Writer)
		for i := range writer.blk {
			writer.blk[i] = 0xff
		}
		h := Header{Name: name, Linkname: link, Mode: int64(mode), Uid: uid, Gid: gid,
			Size: int64(size), Typeflag: flag, Uname: "owner", Gname: "group",
			Devmajor: int64(major), Devminor: int64(minor)}
		if seconds != 0 {
			h.ModTime = time.Unix(int64(seconds), 0)
		}
		var f formatter
		var calls []string
		panicked := false
		point := new(int)
		mark := func(b []byte, arg string) bool {
			offset := -1
			for i := range writer.blk {
				if &writer.blk[i] == &b[0] {
					offset = i
					break
				}
			}
			calls = append(calls, fmt.Sprintf("%d:%d:%s", offset, len(b), arg))
			if len(calls) == 1 {
				for i, got := range writer.blk {
					want := byte(0)
					if i == 156 {
						want = flag
					}
					if got != want {
						t.Fatal("initial template was not reset before formatting")
					}
				}
			}
			if len(calls) == panicAt {
				panic(point)
			}
			if marker {
				if len(calls) == 1 {
					h.Mode += 23
					h.ModTime = time.Unix(12345, 0)
				}
				b[0], b[len(b)-1] = byte(len(calls)), byte(255-len(calls))
			}
			return marker
		}
		func() {
			defer func() {
				if x := recover(); x != nil {
					if x != point {
						panic(x)
					}
					panicked = true
				}
			}()
			got := writer.templateV7Plus(&h, func(b []byte, v string) {
				if !mark(b, fmt.Sprintf("s:%d:%d", len(v), templateV7Digest([]byte(v)))) {
					f.formatString(b, v)
				}
			}, func(b []byte, v int64) {
				if !mark(b, fmt.Sprintf("n:%d", v)) {
					f.formatOctal(b, v)
				}
			})
			if got != &writer.blk {
				t.Fatal("template returned a nonalias block")
			}
		}()
		if f.err != nil && f.err != ErrFieldTooLong {
			t.Fatal(f.err)
		}
		m := 0
		if marker {
			m = 1
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d %d", len(name), mode, uid, gid, size, seconds, major, minor, flag, m, panicAt)
		for _, field := range []string{name, link} {
			for _, b := range []byte(field) {
				fmt.Fprintf(out, " %d", b)
			}
		}
		fmt.Fprintf(out, "\t%s | %t:%t:%d[%s]\n", split, panicked, f.err != nil, templateV7Digest(writer.blk[:]),
			strings.Join(calls, ","))
	}
	paths := []string{"", "/", strings.Repeat("x", 100), strings.Repeat("x", 101), strings.Repeat("d", 155) + "/" + strings.Repeat("z", 100),
		strings.Repeat("d", 156) + "/x", strings.Repeat("d", 155) + "/" + strings.Repeat("z", 101),
		"base/" + strings.Repeat("x", 96) + "/", "/" + strings.Repeat("x", 100), "base/" + strings.Repeat("x", 96) + "\xff",
		"base/" + strings.Repeat("x", 96) + "\x00", strings.Repeat("/", 155) + "x"}
	for i, name := range paths {
		for _, link := range []string{"", "peer", strings.Repeat("l", 99) + "/end"} {
			for panicAt := range 12 {
				for m := range 2 {
					add(name, link, 0644, i-6, 201, i*100, i-6, 11, 12, TypeReg, m == 1, panicAt)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			name := paths[random.IntN(len(paths))]
			if i%2 == 0 {
				name = strings.Repeat("d", random.IntN(161)) + "/" + strings.Repeat("x", random.IntN(106))
			}
			link := paths[random.IntN(len(paths))]
			add(name, link, random.IntN(1024), random.IntN(1<<24)-(1<<20), random.IntN(100),
				random.IntN(513), random.IntN(20)-10, random.IntN(22)-11, random.IntN(100),
				[]byte{TypeReg, TypeSymlink, TypeDir}[i%3], i%2 == 0, random.IntN(18))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
