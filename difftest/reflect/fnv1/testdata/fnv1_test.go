package reflect_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestGoLeanFNV1(t *testing.T) {
	var rows strings.Builder
	emit := func(seed uint32, bytes []byte) {
		fmt.Fprint(&rows, seed)
		for _, b := range bytes {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%d\n", reflect.GoLeanFNV1(seed, bytes...))
	}
	for _, seed := range []uint32{0, 1, 0x80000000, 0xffffffff, 2166136261} {
		emit(seed, nil)
		emit(seed, []byte{0xff, 0x00, 0x80})
		for b := range 256 {
			emit(seed, []byte{byte(b)})
		}
	}
	for _, stream := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(stream, 0))
		for range 20000 {
			seed := random.Uint32()
			bytes := make([]byte, random.IntN(33))
			for i := range bytes {
				bytes[i] = byte(random.Uint32())
			}
			emit(seed, bytes)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_FNV1"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
