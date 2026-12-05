package gif

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanGIFExtensions(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_GIF_EXTENSIONS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Data        []byte
		Transparent int
		Want        string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	status := func(err error) string {
		if err == nil {
			return "ok"
		}
		msg := err.Error()
		switch {
		case err == io.ErrUnexpectedEOF, strings.HasPrefix(msg, "gif: reading extension:"):
			return "short"
		case strings.HasPrefix(msg, "gif: can't read graphic control:"):
			return "control-short"
		case strings.HasPrefix(msg, "gif: invalid graphic control extension block size:"):
			return "size"
		case strings.HasPrefix(msg, "gif: invalid graphic control extension block terminator:"):
			return "terminator"
		case strings.HasPrefix(msg, "gif: unknown extension"):
			return "unknown"
		default:
			return msg
		}
	}
	for i, tc := range cases {
		input := bytes.NewReader(tc.Data)
		reset := func() decoder {
			input.Reset(tc.Data)
			return decoder{r: input, loopCount: -1, delayTime: 9, disposalMethod: 7, transparentIndex: 12, hasTransparentIndex: tc.Transparent == 1}
		}
		summary := func(d decoder, err error) string {
			return fmt.Sprintf("%s:%d:%d:%d:%d:%d:%t", status(err), input.Len(), d.loopCount, d.disposalMethod, d.delayTime, d.transparentIndex, d.hasTransparentIndex)
		}
		d := reset()
		err := d.readGraphicControl()
		control := summary(d, err)
		d = reset()
		err = d.readExtension()
		extension := summary(d, err)
		d = reset()
		n, err := d.readBlock()
		parts := make([]string, n)
		for j, b := range d.tmp[:n] {
			parts[j] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%s|%s|%s:%d:%s", control, extension, status(err), input.Len(), strings.Join(parts, ","))
		if got != tc.Want {
			t.Fatalf("case %d input %x: got %q; want %q", i, tc.Data, got, tc.Want)
		}
	}
}
