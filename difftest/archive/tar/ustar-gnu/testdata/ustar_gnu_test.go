package tar

import (
	"bufio"
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"
)

var formatWriterSinkErr = errors.New("scripted format header sink")

type formatWriterSink struct {
	fail, allowance int
	events          []string
}

func (s *formatWriterSink) Write(data []byte) (int, error) {
	n := len(data)
	var err error
	if len(s.events)+1 == s.fail {
		n = min(n, s.allowance)
		err = formatWriterSinkErr
	}
	s.events = append(s.events, fmt.Sprintf("%d:%d:%d", len(data), n, formatWriterDigest(data)))
	return n, err
}

func formatWriterDigest(data []byte) uint64 {
	h := fnv.New64a()
	h.Write(data)
	return h.Sum64()
}

func formatWriterStatus(err error) string {
	switch err {
	case nil:
		return "ok"
	case formatWriterSinkErr:
		return "sink"
	case ErrFieldTooLong:
		return "field"
	}
	if strings.HasPrefix(err.Error(), "archive/tar: missed writing ") {
		return "missed"
	}
	return "unexpected:" + err.Error()
}

func formatWriterResult(w *Writer, s *formatWriterSink, err error) string {
	return fmt.Sprintf("%s:%s:%d:%d[%s]", formatWriterStatus(err), formatWriterStatus(w.err),
		w.curr.logicalRemaining(), w.pad, strings.Join(s.events, ","))
}

func TestGoLeanTarUSTARGNU(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_USTAR_GNU"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	names := []string{"file", strings.Repeat("n", 100), strings.Repeat("n", 101),
		strings.Repeat("d", 90) + "/sub/" + strings.Repeat("f", 8),
		strings.Repeat("d", 155) + "/" + strings.Repeat("f", 100),
		strings.Repeat("d", 156) + "/" + strings.Repeat("f", 99),
		"base/" + strings.Repeat("d", 95) + "/",
		strings.Repeat("d", 99) + "/" + strings.Repeat("f", 10)}
	links := []string{"", "peer", strings.Repeat("l", 100), strings.Repeat("l", 101),
		strings.Repeat("l", 99) + "/end"}
	add := func(pending, pad, fail, allowance, size, flag, uid, mode, date int, name, link string) {
		newWriter := func() (*Writer, *formatWriterSink) {
			sink := &formatWriterSink{fail: fail, allowance: allowance}
			w := NewWriter(sink)
			w.curr = &regFileWriter{w: sink, nb: int64(pending)}
			w.pad = int64(pad)
			return w, sink
		}
		h := Header{Name: name, Linkname: link, Size: int64(size), Typeflag: byte(flag),
			Uid: uid, Gid: 17, Mode: int64(mode), Uname: "owner", Gname: "group", ModTime: time.Unix(42, 0)}
		if date != 0 {
			h.AccessTime, h.ChangeTime = time.Unix(-5, 0), time.Unix(int64(date), 0)
		}
		u, uSink := newWriter()
		uHdr := h
		uErr := u.writeUSTARHeader(&uHdr)

		g, gSink := newWriter()
		gHdr := h
		gErr := g.writeGNUHeader(&gHdr)
		if gHdr.Name != name || gHdr.Linkname != link {
			t.Fatal("writeGNUHeader mutated name or link")
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d", pending, pad, fail, allowance, size, flag, uid, mode, date, len(name))
		for _, field := range []string{name, link} {
			for _, b := range []byte(field) {
				fmt.Fprintf(out, " %d", b)
			}
		}
		fmt.Fprintf(out, "\t%d:%d:%s | %s\n", len(uHdr.Name), formatWriterDigest([]byte(uHdr.Name)),
			formatWriterResult(u, uSink, uErr), formatWriterResult(g, gSink, gErr))
	}
	for i, name := range names {
		for j, link := range links {
			for fail := range 9 {
				for _, size := range []int{0, 1, 512} {
					add(0, 7, fail, size/2, size, []int{TypeReg, TypeSymlink, TypeDir}[j%3],
						[]int{1, -3, 1 << 22}[i%3], 0644, i%2, name, link)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			pending := 0
			if i%10 == 0 {
				pending = random.IntN(10)
			}
			add(pending, random.IntN(512), random.IntN(9), random.IntN(513), random.IntN(513),
				[]int{TypeReg, TypeSymlink, TypeDir}[random.IntN(3)], random.IntN(1<<24)-(1<<20),
				random.IntN(1024), random.IntN(20), names[random.IntN(len(names))], links[random.IntN(len(links))])
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
