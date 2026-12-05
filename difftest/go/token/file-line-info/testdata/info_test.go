package token

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanLineInfo(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_LINE_INFO_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	names := []string{"", "δ.go", "bad\xff\x00.go"}
	for row := 0; ; row++ {
		var size, present, last, offset, filename, line, column int
		var add bool
		n, err := fmt.Fscan(input, &size, &present, &last, &offset, &filename, &line, &column, &add)
		if n == 0 && err == io.EOF && row > 0 {
			return
		}
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		for _, legacy := range []bool{false, true} {
			var prior []lineInfo
			if present == 1 {
				prior = []lineInfo{{last, names[0], 7, 9}}
			}
			target := File{size: size, infos: slices.Clone(prior)}
			wantColumn := column
			if legacy {
				target.AddLineInfo(offset, names[filename], line)
				wantColumn = 1
			} else {
				target.AddLineColumnInfo(offset, names[filename], line, column)
			}
			if add {
				prior = append(prior, lineInfo{offset, names[filename], line, wantColumn})
			}
			if !slices.Equal(target.infos, prior) || (target.infos == nil) != (prior == nil) {
				t.Fatalf("row %d legacy=%t: got %#v, want %#v", row, legacy, target.infos, prior)
			}
		}
	}
}
