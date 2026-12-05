package comment

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"unicode"
)

type splitObservation struct {
	before, name string
	ok           bool
}

func splitReference(raw string) splitObservation {
	parts := strings.Split(raw, ".")
	name := parts[len(parts)-1]
	runes := []rune(name)
	if len(runes) == 0 || !unicode.IsUpper(runes[0]) || !unicode.IsLetter(runes[0]) {
		return splitObservation{before: raw}
	}
	for _, r := range runes[1:] {
		if !unicode.IsLetter(r) && r != '_' && !(r >= '0' && r <= '9') {
			return splitObservation{before: raw}
		}
	}
	return splitObservation{strings.Join(parts[:len(parts)-1], "."), name, true}
}

func validPathReference(path string) bool {
	if strings.HasPrefix(path, "-") {
		return false
	}
	for _, elem := range strings.Split(path, "/") {
		if elem == "" || elem[0] == '.' || elem[len(elem)-1] == '.' {
			return false
		}
		for i := range len(elem) {
			b := elem[i]
			if !('A' <= b && b <= 'Z') && !('a' <= b && b <= 'z') &&
				!('0' <= b && b <= '9') && !strings.ContainsRune("-.~_+", rune(b)) {
				return false
			}
		}
	}
	return true
}

type packageObservation struct {
	path       string
	ok, called bool
	panicValue any
}

func putName(rows *strings.Builder, value string) {
	fmt.Fprintf(rows, " %d", len(value))
	for i := range len(value) {
		fmt.Fprintf(rows, " %d", value[i])
	}
}

func nameWire(value string) string {
	var out strings.Builder
	for i := range len(value) {
		if i != 0 {
			out.WriteByte(',')
		}
		fmt.Fprint(&out, value[i])
	}
	return out.String()
}

func TestGoLeanDocNames(t *testing.T) {
	var rows strings.Builder
	add := func(raw, target string, mode int, nilEmbedded bool) {
		t.Helper()
		before, name, found := splitDocName(raw)
		gotSplit := splitObservation{before, name, found}
		if want := splitReference(raw); gotSplit != want {
			t.Fatalf("splitDocName(%q)=%+v, want %+v", raw, gotSplit, want)
		}
		var receiver *parseDoc
		calls := 0
		if mode == 0 && nilEmbedded {
			receiver = &parseDoc{}
		}
		if mode != 0 {
			receiver = &parseDoc{Parser: &Parser{}}
		}
		marker := new(int)
		if mode >= 2 {
			receiver.Parser.LookupPackage = func(input string) (string, bool) {
				calls++
				if input != raw || calls != 1 {
					t.Fatalf("callback called %d times with %q, want once with %q", calls, input, raw)
				}
				if mode == 4 {
					panic(marker)
				}
				return target, mode == 3
			}
		}
		got := func() (result packageObservation) {
			defer func() { result.panicValue = recover(); result.called = calls != 0 }()
			result.path, result.ok = receiver.lookupPkg(raw)
			return
		}()
		valid := validPathReference(raw)
		var want packageObservation
		switch {
		case strings.Contains(raw, "/"):
			if valid {
				want.path, want.ok = raw, true
			}
		case mode == 0:
			if got.panicValue == nil {
				t.Fatalf("nil parse lookup of %q did not panic", raw)
			}
			want.panicValue = got.panicValue
		case mode == 4:
			want.called, want.panicValue = true, marker
		case mode == 3:
			want.called, want.path, want.ok = true, target, true
		default:
			want.path, want.ok = DefaultLookupPackage(raw)
			want.called = mode == 2
		}
		if got != want {
			t.Fatalf("lookupPkg(%q) mode=%d nilEmbedded=%t: got %+v want %+v", raw, mode, nilEmbedded, got, want)
		}

		validation := 0
		if valid {
			validation = 1
		}
		fmt.Fprintf(&rows, "%d %d", mode, validation)
		putName(&rows, raw)
		putName(&rows, target)
		fmt.Fprintf(&rows, "|%t:%s:%s | %t:", gotSplit.ok, nameWire(gotSplit.before), nameWire(gotSplit.name), got.called)
		if got.panicValue != nil {
			fmt.Fprintln(&rows, "panic")
		} else {
			fmt.Fprintf(&rows, "%t:%s\n", got.ok, nameWire(got.path))
		}
	}
	cases := []struct {
		raw, target string
		mode        int
		nilEmbedded bool
	}{
		{"T", "", 1, false}, {"pkg.T", "", 1, false}, {".T", "", 1, false}, {"pkg.", "", 1, false},
		{"pkg.Éclair2", "", 1, false}, {"pkg.Éclair٢", "", 1, false}, {"Thing\xff", "", 1, false},
		{"math", "custom/math", 3, false}, {"math", "", 3, false}, {"math", "ignored", 2, false},
		{"unknown", "ignored", 4, false}, {"unknown", "", 0, false}, {"unknown", "", 0, true},
		{"go/doc", "ignored", 4, false}, {"go/doc", "", 0, false}, {"go//doc", "", 0, true},
	}
	for _, c := range cases {
		add(c.raw, c.target, c.mode, c.nilEmbedded)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ_ .-0123/"
			buf := make([]byte, random.IntN(21))
			for j := range buf {
				buf[j] = alphabet[random.IntN(len(alphabet))]
			}
			raw := string(buf)
			switch random.IntN(7) {
			case 0:
				raw += ".Upper"
			case 1:
				raw += ".Παράδειγμα"
			case 2:
				raw = "example.test/pkg" + raw
			case 3:
				raw += "\xff"
			case 4:
				raw = "math"
			case 5:
				raw = "go/doc"
			}
			target := ""
			if random.IntN(2) == 0 {
				target = "local/" + string(buf)
			}
			add(raw, target, random.IntN(5), random.IntN(2) == 0)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_DOC_COMMENT_DOC_NAMES_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
