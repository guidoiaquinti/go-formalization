package tar

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func paxTextWire(s string) string {
	var out strings.Builder
	for i, b := range []byte(s) {
		if i != 0 {
			out.WriteByte('.')
		}
		out.WriteString(strconv.Itoa(int(b)))
	}
	return out.String()
}

func framedPAXText(body string) string {
	for size := len(body); ; size++ {
		prefix := strconv.Itoa(size) + " "
		if len(prefix)+len(body) == size {
			return prefix + body
		}
	}
}

func TestGoLeanTarPAXText(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_PAX_TEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(ts string, secs, nanos int64, key, value, record string) {
		t.Helper()
		pt, err := parsePAXTime(ts)
		parsedTime := "header"
		switch err {
		case nil:
			parsedTime = fmt.Sprintf("%d:%d", pt.Unix(), pt.Nanosecond())
		case ErrHeader:
			if !pt.IsZero() {
				t.Fatalf("parsePAXTime(%q) returned nonzero time on an error", ts)
			}
		default:
			t.Fatal(err)
		}
		gotKey, gotValue, tail, err := parsePAXRecord(record)
		parsedRecord := "header:" + paxTextWire(tail)
		switch err {
		case nil:
			parsedRecord = strings.Join([]string{paxTextWire(gotKey), paxTextWire(gotValue), paxTextWire(tail)}, ":")
		case ErrHeader:
			if gotKey != "" || gotValue != "" || tail != record {
				t.Fatalf("parsePAXRecord preserved the wrong failure state for %q", record)
			}
		default:
			t.Fatal(err)
		}
		f, err := formatPAXRecord(key, value)
		formatted := "header"
		switch err {
		case nil:
			formatted = paxTextWire(f)
		case ErrHeader:
			if f != "" {
				t.Fatalf("formatPAXRecord returned text on error for %q", key)
			}
		default:
			t.Fatal(err)
		}
		fmt.Fprintf(out, "%d %d %d %d %d", secs, nanos, len(ts), len(key), len(value))
		for _, field := range []string{ts, key, value, record} {
			for _, b := range []byte(field) {
				fmt.Fprintf(out, " %d", b)
			}
		}
		fmt.Fprintf(out, "\t%s | %s | %s | %s | %t\n", parsedTime, formatPAXTime(time.Unix(secs, nanos)),
			parsedRecord, formatted, validPAXRecord(key, value))
	}
	times := []string{"", "-", "0", "-0", "+0", "-0.5", "+0.00500", "-1.000000001", "-1.", ".3", "7.12345678975",
		"7.123456789q", "1.5.0", "99999999999999999999999", "-9223372036854775809", "2.+1", " 3", "+0000007.1", "3.-7"}
	keys := []string{"k", "path", "linkpath", "uname", "gname", "extra", "", "a=b", "a\x00b", "space key"}
	fractions := []int64{0, 1, 10000000, 500000000, 999999999}
	values := []string{"", "a", "val=ue", "two\nlines", "nul\x00byte", strings.Repeat("x", 93), strings.Repeat("x", 94)}
	for i, ts := range times {
		for j, key := range keys {
			for k, value := range values {
				add(ts, int64(i%5-2), fractions[(j+k)%len(fractions)], key, value, framedPAXText(key+"="+value+"\n")+"tail")
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			secs := random.Int64N(1<<40) - (1 << 39)
			nanos := random.Int64N(1000000000)
			ts := strconv.FormatInt(secs, 10)
			if i%6 == 0 {
				ts = "-0"
			}
			ts += "." + strings.Repeat("0", i%11) + strconv.FormatInt(nanos, 10)
			if i%7 == 0 {
				ts += "?"
			}
			key := keys[random.IntN(len(keys))]
			value := values[random.IntN(len(values))]
			if i%3 == 0 {
				value = strings.Repeat("x", random.IntN(128))
			}
			framed := framedPAXText(key + "=" + value + "\n")
			switch i % 8 {
			case 1:
				framed += "more"
			case 2:
				framed = framed[:len(framed)-1]
			case 3:
				framed = "1" + framed
			case 4:
				framed = "abc"
			case 5:
				framed = framedPAXText("no equals\n")
			case 6:
				framed = framed[:len(framed)-1] + "!"
			}
			add(ts, secs, nanos, key, value, framed)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
