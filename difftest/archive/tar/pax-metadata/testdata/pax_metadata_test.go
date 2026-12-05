package tar

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

var paxMetadataReadError = errors.New("scripted PAX source error")

type paxMetadataErrorReader struct{}

func (paxMetadataErrorReader) Read([]byte) (int, error) { return 0, paxMetadataReadError }

type paxMetadataPair struct{ key, value string }

func paxMetadataFrame(k, v string) string {
	body := " " + k + "=" + v + "\n"
	for size := len(body); ; size++ {
		prefix := strconv.Itoa(size)
		if len(prefix)+len(body) == size {
			return prefix + body
		}
	}
}

func paxMetadataPairs(entries map[string]string) string {
	out := make([]string, 0, len(entries))
	for _, k := range slices.Sorted(maps.Keys(entries)) {
		out = append(out, k+"="+entries[k])
	}
	return strings.Join(out, ",")
}

func paxMetadataTime(t time.Time) string {
	if t.IsZero() {
		return "zero"
	}
	return fmt.Sprintf("%d:%d", t.Unix(), t.Nanosecond())
}

func TestGoLeanTarPAXMetadata(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_PAX_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(mode, existing int, records []paxMetadataPair) {
		t.Helper()
		expected := make(map[string]string)
		var framed strings.Builder
		for _, record := range records {
			framed.WriteString(paxMetadataFrame(record.key, record.value))
			expected[record.key] = record.value
		}
		if mode == 1 {
			framed.WriteString("5 xyz\n")
		}
		body := framed.String()
		var reader io.Reader = strings.NewReader(body)
		if mode == 2 {
			reader = io.MultiReader(reader, paxMetadataErrorReader{})
		}
		got, err := parsePAX(reader)
		parsed := ""
		switch mode {
		case 1:
			if got != nil || err != ErrHeader {
				t.Fatalf("malformed record gave %v, %v", got, err)
			}
			parsed = "!header"
		case 2:
			if got != nil || err != paxMetadataReadError {
				t.Fatalf("injected read error gave %v, %v", got, err)
			}
			parsed = "!source"
		default:
			if err != nil || got == nil || !maps.Equal(got, expected) {
				t.Fatalf("wanted independent records %v, got %v, %v", expected, got, err)
			}
			parsed = paxMetadataPairs(got)
		}
		h := Header{
			Name: "base", Linkname: "anchor", Uname: "owner", Gname: "group",
			Uid: 11, Gid: 22, Size: 33, AccessTime: time.Unix(44, 0), ModTime: time.Unix(55, 0),
			ChangeTime: time.Unix(66, 0), PAXRecords: map[string]string{"old": "kept"},
			Mode: 0644, Typeflag: TypeReg, Devmajor: 17, Devminor: 42, Format: FormatUSTAR,
		}
		if existing == 1 {
			h.Xattrs = map[string]string{"user.keep": "prior"}
		}
		status := "ok"
		err = mergePAX(&h, expected)
		if err != nil {
			if err != ErrHeader {
				t.Fatal(err)
			}
			status = "header"
		}
		if h.Mode != 0644 || h.Typeflag != TypeReg || h.Devmajor != 17 || h.Devminor != 42 || h.Format != FormatUSTAR {
			t.Fatal("mergePAX modified unrelated header fields")
		}
		if status == "ok" {
			expected["alias"] = "probe"
			if h.PAXRecords["alias"] != "probe" {
				t.Fatal("mergePAX did not install the record map")
			}
			delete(expected, "alias")
		}
		attrs := "-"
		if h.Xattrs != nil {
			attrs = paxMetadataPairs(h.Xattrs)
		}
		merged := fmt.Sprintf("%s:%s:%s:%s:%s:%d:%d:%d:%s:%s:%s:%s:%s",
			status, h.Name, h.Linkname, h.Uname, h.Gname, h.Uid, h.Gid, h.Size,
			paxMetadataTime(h.AccessTime), paxMetadataTime(h.ModTime), paxMetadataTime(h.ChangeTime),
			attrs, paxMetadataPairs(h.PAXRecords))
		fmt.Fprintf(out, "%d %d", mode, existing)
		for _, b := range []byte(body) {
			fmt.Fprintf(out, " %d", b)
		}
		fmt.Fprintf(out, "\t%s | %s\n", parsed, merged)
	}
	keys := []string{"path", "linkpath", "uname", "gname", "uid", "gid", "size",
		"atime", "mtime", "ctime", "SCHILY.xattr.user.keep", "SCHILY.xattr.user.new", "custom"}
	value := func(key string, n int) string {
		switch key {
		case "atime", "mtime", "ctime":
			return fmt.Sprintf("%d.%07d", n-50, n)
		case "uid", "gid", "size":
			return strconv.Itoa(n - 50)
		default:
			return fmt.Sprintf("value%d", n)
		}
	}
	for mode := range 3 {
		for existing := range 2 {
			add(mode, existing, nil)
			for _, k := range keys {
				for _, n := range []int{0, 1, 50, 99} {
					add(mode, existing, []paxMetadataPair{{k, value(k, n)}, {k, ""}, {k, value(k, n+1)}})
				}
				add(mode, existing, []paxMetadataPair{{k, ""}})
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			var records []paxMetadataPair
			mode := 0
			if i%10 == 0 {
				key := keys[4+random.IntN(6)]
				records = []paxMetadataPair{{key, "invalid"}}
			} else {
				if i%10 == 1 {
					mode = 1
				} else if i%10 == 2 {
					mode = 2
				}
				for range random.IntN(13) {
					key := keys[random.IntN(len(keys))]
					v := value(key, random.IntN(100))
					if random.IntN(5) == 0 {
						v = ""
					}
					records = append(records, paxMetadataPair{key, v})
				}
			}
			add(mode, random.IntN(2), records)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
