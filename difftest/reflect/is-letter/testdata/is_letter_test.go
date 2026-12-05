package reflect_test

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

func TestGoLeanReflectIsLetter(t *testing.T) {
	request, err := os.Open(os.Getenv("GOLEAN_REFLECT_IS_LETTER_IN"))
	if err != nil {
		t.Fatal(err)
	}
	defer request.Close()
	result, err := os.Create(os.Getenv("GOLEAN_REFLECT_IS_LETTER_OUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer result.Close()
	rows := bufio.NewWriter(result)
	scan := bufio.NewScanner(request)
	for scan.Scan() {
		a, b, ok := strings.Cut(scan.Text(), " ")
		if !ok {
			t.Fatalf("invalid batch %q", scan.Text())
		}
		start, err := strconv.ParseInt(a, 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		count, err := strconv.Atoi(b)
		if err != nil {
			t.Fatal(err)
		}
		for i := range count {
			r := rune(start + int64(i))
			want := r == '_' || unicode.Is(unicode.Letter, r)
			got := reflect.GoLeanIsLetter(r)
			if got != want {
				t.Fatalf("rune %d (0x%x): reflect returned %t, oracle returned %t", r, uint32(r), got, want)
			}
			if got {
				fmt.Fprint(rows, "1")
			} else {
				fmt.Fprint(rows, "0")
			}
		}
		fmt.Fprintln(rows)
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
