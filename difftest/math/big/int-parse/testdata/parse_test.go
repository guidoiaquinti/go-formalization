package big

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanIntParse(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INT_PARSE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(bufio.NewReader(f))
	wire := func(r *strings.Reader) string {
		data, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		cells := make([]string, len(data))
		for i, b := range data {
			cells[i] = strconv.Itoa(int(b))
		}
		return strings.Join(cells, ",")
	}
	msg := func(err error) string {
		if err == nil {
			return ""
		}
		return err.Error()
	}
	for row := 0; ; row++ {
		var c struct {
			Base       int
			Text, Want string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned integer parsing rows", row)
				return
			}
			t.Fatal(err)
		}
		r := strings.NewReader(c.Text)
		negative, err := scanSign(r)
		sign := fmt.Sprintf("%t:%s:%s", negative, msg(err), wire(r))
		r.Reset(c.Text)
		m, base, count, err := nat{111}.scan(r, c.Base, false)
		natural := fmt.Sprintf("%s:%d:%d:%s:%s", (&Int{abs: m}).String(), base, count, msg(err), wire(r))

		r.Reset(c.Text)
		z := NewInt(-111)
		v, base, err := z.scan(r, c.Base)
		readResult := func(v *Int, wantOK bool) string {
			if (v != nil) != wantOK || v != nil && v != z {
				t.Fatalf("row %d inconsistent success / receiver", row)
			}
			if v == nil {
				return "-"
			}
			return v.String()
		}
		scanned := fmt.Sprintf("%s:%d:%s:%s", readResult(v, err == nil), base, msg(err), wire(r))

		r.Reset(c.Text)
		z.SetInt64(-111)
		v, ok := z.setFromScanner(r, c.Base)
		from := fmt.Sprintf("%s:%s", readResult(v, ok), wire(r))
		z.SetInt64(-111)
		v, ok = z.SetString(c.Text, c.Base)
		set := readResult(v, ok)

		if got := strings.Join([]string{sign, natural, scanned, from, set}, "|"); got != c.Want {
			t.Fatalf("row %d %+v got %q", row, c, got)
		}
	}
}
