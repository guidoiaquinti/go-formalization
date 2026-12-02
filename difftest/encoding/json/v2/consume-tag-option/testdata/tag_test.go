package json

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanConsumeTagOption(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSUME_TAG_OPTION"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Expected string
		Allow           bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60014 {
		t.Fatalf("got %d cases, want 60014", len(rows))
	}
	for i, row := range rows {
		value, size, err := consumeTagOption(row.Input, row.Allow)
		status := "ok"
		switch {
		case err == nil:
		case err == io.ErrUnexpectedEOF:
			status = "eof"
		case strings.HasPrefix(err.Error(), "invalid character "):
			status = "start"
		case strings.HasPrefix(err.Error(), "invalid single-quoted string: "):
			status = "badquote"
		case strings.HasPrefix(err.Error(), "single-quoted string not terminated: "):
			status = "unterminated"
		default:
			t.Fatalf("row %d %+v: unexpected error %v", i, row, err)
		}
		var octets []string
		for _, b := range []byte(value) {
			octets = append(octets, strconv.Itoa(int(b)))
		}
		if got := fmt.Sprintf("%d|%s|%s", size, status, strings.Join(octets, ",")); got != row.Expected {
			t.Fatalf("row %d %+v: got %q", i, row, got)
		}
	}
	t.Logf("%d consumeTagOption cases passed", len(rows))
}
