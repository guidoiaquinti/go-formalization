package sha1

import (
	"bytes"
	"encoding/gob"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanSHA1ConsumeUint32(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SHA1_CONSUME_UINT32"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input []byte
		Word  uint32
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60012 {
		t.Fatalf("got %d cases, want 60012", len(rows))
	}
	for i, row := range rows {
		if len(row.Input) < 4 {
			func() {
				defer func() {
					if _, ok := recover().(runtime.Error); !ok {
						t.Errorf("row %d: expected a runtime panic", i)
					}
				}()
				consumeUint32(row.Input)
			}()
			continue
		}
		input := bytes.Clone(row.Input)
		tail, word := consumeUint32(input)
		want := row.Input[4:]
		if word != row.Word || !bytes.Equal(tail, want) ||
			(len(tail) != 0 && &tail[0] != &input[4]) || !bytes.Equal(input, row.Input) {
			t.Fatalf("row %d: unexpected word %08x or suffix %x", i, word, tail)
		}
	}
	t.Logf("%d consumeUint32 cases passed", len(rows))
}
