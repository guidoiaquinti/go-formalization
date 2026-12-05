package gob

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanGobToInt(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_GOB_TO_INT_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	checkWord := func(word uint64) {
		t.Helper()
		want := int64(word / 2)
		if word%2 == 1 {
			want = -want - 1
		}
		got := toInt(word)
		if got != want {
			t.Fatalf("toInt(%#x) = %d, want %d", word, got, want)
		}
		if _, err := fmt.Fprintln(rows, word, got); err != nil {
			t.Fatal(err)
		}
	}
	for word := range uint64(1 << 16) {
		checkWord(word)
	}
	for _, word := range []uint64{1 << 16, 1<<16 + 1, 1<<63 - 1, 1 << 63, 1<<63 + 1, math.MaxUint64 - 2, math.MaxUint64 - 1, math.MaxUint64} {
		checkWord(word)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			checkWord(random.Uint64())
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
