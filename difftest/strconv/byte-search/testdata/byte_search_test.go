package strconv_test

import (
	"bufio"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanByteSearch(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_BYTE_SEARCH"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var count int
	for scanner.Scan() {
		var c struct {
			Input []byte
			Key   byte
			Index int
		}
		if err := json.Unmarshal(scanner.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		index := strconv.GoLeanByteSearchIndex(string(c.Input), c.Key)
		contains := strconv.GoLeanByteSearchContains(string(c.Input), c.Key)
		if index != c.Index || contains != (c.Index >= 0) {
			t.Fatalf("search %x for %#02x = (%d, %t), want (%d, %t)", c.Input, c.Key, index, contains, c.Index, c.Index >= 0)
		}
		count++
	}
	if err := scanner.Err(); err != nil || count == 0 {
		t.Fatalf("read %d fixtures: %v", count, err)
	}
	t.Logf("matched %d pinned index and contains results", count)
}
