package doc

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"unicode"
)

func sentenceReference(raw string) string {
	type decoded struct {
		value  rune
		offset int
	}
	var positions []decoded
	for i, r := range raw {
		if r == '\r' || r == '\n' || r == '\t' {
			r = ' '
		}
		positions = append(positions, decoded{r, i})
	}
	for i := 1; i < len(positions); i++ {
		switch positions[i-1].value {
		case '。', '．':
			return raw[:positions[i].offset]
		case '.':
			if positions[i].value != ' ' {
				continue
			}
			oneUpper := i >= 2 && unicode.IsUpper(positions[i-2].value)
			if i >= 3 && unicode.IsUpper(positions[i-3].value) {
				oneUpper = false
			}
			if !oneUpper {
				return raw[:positions[i].offset]
			}
		}
	}
	return raw
}

func TestGoLeanFirstSentence(t *testing.T) {
	var rows strings.Builder
	add := func(raw, want string) {
		t.Helper()
		got := firstSentence(raw)
		if got != want {
			t.Fatalf("firstSentence(%q) = %q, want %q", raw, got, want)
		}
		rows.WriteByte('0')
		for i := range len(raw) {
			fmt.Fprintf(&rows, " %d", raw[i])
		}
		rows.WriteString("|bytes:")
		for i := range len(got) {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, got[i])
		}
		rows.WriteByte('\n')
	}
	for _, f := range []struct{ raw, want string }{
		{"", ""}, {".", "."}, {"No break", "No break"},
		{"first. second", "first."}, {"A. Name continues. Second", "A. Name continues."},
		{"AB. Name continues", "AB."}, {"É. continues. Next", "É. continues."},
		{"αÉ.\tcontinues. Next", "αÉ.\tcontinues."}, {"ＡÉ.\tSecond", "ＡÉ."},
		{"first.\nsecond", "first."}, {"first.\rsecond", "first."},
		{"一句。次", "一句。"}, {"全角．次", "全角．"}, {"全角．", "全角．"},
		{"abc\xff\x00.\tsecond", "abc\xff\x00."},
	} {
		if got := sentenceReference(f.raw); got != f.want {
			t.Fatalf("reference(%q)=%q want %q", f.raw, got, f.want)
		}
		add(f.raw, f.want)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			const alphabet = "abcdefghijklmnopqrstuvwxyz ABCDEFGHIJKLMNOPQRSTUVWXYZ.!?\t\r\n\x00\xff"
			buf := make([]byte, random.IntN(21))
			for j := range buf {
				buf[j] = alphabet[random.IntN(len(alphabet))]
			}
			raw := string(buf)
			switch random.IntN(8) {
			case 0:
				raw = "A. " + raw
			case 1:
				raw = "É.\t" + raw
			case 2:
				raw += "。 net"
			case 3:
				raw += "．次"
			case 4:
				raw = "first.\r\n" + raw
			case 5:
				raw = "ΑΒ. " + raw
			case 6:
				raw += ".\xc2\xa0tail"
			}
			add(raw, sentenceReference(raw))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_DOC_FIRST_SENTENCE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
