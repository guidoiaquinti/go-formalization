package jpeg

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanJPEGUnreadStuffed(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_UNREAD_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		var d decoder
		var want string
		var cursor, unreadable, count int
		var a, mask uint32
		if _, err := fmt.Sscan(scanner.Text(), &d.bytes.i, &d.bytes.nUnreadable,
			&d.bits.a, &d.bits.n, &d.bits.m, &cursor, &unreadable, &a, &count, &mask); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		d.bytes.j = len(d.bytes.buf)
		d.unreadByteStuffedByte()
		want = fmt.Sprint(cursor, " ", unreadable, " ", a, " ", count, " ", mask)
		got := fmt.Sprint(d.bytes.i, " ", d.bytes.nUnreadable, " ", d.bits.a, " ", d.bits.n, " ", d.bits.m)
		if got != want || d.bytes.j != len(d.bytes.buf) {
			t.Fatalf("case %d (%s): Go %s, Lean %s, buffer limit %d", i, scanner.Text(), got, want, d.bytes.j)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
