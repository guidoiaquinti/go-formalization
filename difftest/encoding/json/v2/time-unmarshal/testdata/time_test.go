package json

import (
	"encoding/gob"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestGoLeanTimeArshalerUnmarshal(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_UNMARSHAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Mode            int
		Input, Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 26 {
		t.Fatalf("got %d cases, want 26", len(rows))
	}
	for _, row := range rows {
		codec := timeArshaler{tt: time.Unix(12345, 99)}
		switch row.Mode {
		case 0:
		case 1:
			codec.looseRFC3339 = true
		case 2:
			codec.base, codec.format = math.MaxUint, "2006/01/02"
		default:
			codec.base = []uint64{1, 1000, 1000000, 1000000000}[row.Mode-3]
		}
		err := codec.unmarshal([]byte(row.Input))
		var status string
		var parse *time.ParseError
		switch {
		case err == nil:
			status = "ok"
		case errors.Is(err, strconv.ErrSyntax):
			status = "syntax"
		case errors.Is(err, strconv.ErrRange):
			status = "range"
		case errors.As(err, &parse):
			switch {
			case !codec.tt.IsZero() && parse.LayoutElem == "15":
				status = "hour"
			case !codec.tt.IsZero() && parse.LayoutElem == ".":
				status = "comma"
			case !codec.tt.IsZero() && parse.Message == ": timezone hour out of range":
				status = "zone-hour"
			case !codec.tt.IsZero() && parse.Message == ": timezone minute out of range":
				status = "zone-minute"
			default:
				status = "parse"
			}
		default:
			t.Fatalf("row %+v: unexpected error: %v", row, err)
		}
		payload := "zero"
		if !codec.tt.IsZero() {
			payload = fmt.Sprintf("%d:%d", codec.tt.Unix(), codec.tt.Nanosecond())
		}
		if got := payload + "|" + status; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d timeArshaler.unmarshal cases passed", len(rows))
}
