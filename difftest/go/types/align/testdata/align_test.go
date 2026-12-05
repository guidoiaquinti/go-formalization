package types

import (
	"bufio"
	"fmt"
	"math"
	"math/big"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesAlign(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_ALIGN"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	flags := []int64{math.MinInt64, -8, -1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 16, math.MaxInt64}
	values := []int64{math.MinInt64, -8, -1, 0, 1, 2, 3, 4, 7, 8, 9, 15, 16, 17,
		math.MaxInt64 - 8, math.MaxInt64 - 7, math.MaxInt64 - 6, math.MaxInt64 - 5,
		math.MaxInt64 - 4, math.MaxInt64 - 3, math.MaxInt64 - 2, math.MaxInt64 - 1, math.MaxInt64}
	add := func(x, a int64) {
		t.Helper()
		want := "assertion panic"
		if x >= 0 && (a == 1 || a == 2 || a == 4 || a == 8) {
			rounded := big.NewInt(x)
			if remainder := x % a; remainder != 0 {
				rounded.Add(rounded, big.NewInt(a-remainder))
			}
			want = strconv.FormatInt(int64(rounded.Uint64()), 10)
		}
		var got string
		func() {
			defer func() {
				if raised := recover(); raised != nil {
					msg, ok := raised.(string)
					if !ok || !strings.HasSuffix(filepath.ToSlash(msg), "/go/types/sizes.go:341: assertion failed") {
						t.Fatalf("align(%d, %d): unexpected panic %T %v", x, a, raised, raised)
					}
					got = "assertion panic"
				}
			}()
			got = strconv.FormatInt(align(x, a), 10)
		}()
		if got != want {
			t.Fatalf("align(%d, %d) = %q, want %q", x, a, got, want)
		}
		fmt.Fprintf(rows, "%d %d|%s\n", x, a, got)
	}
	for _, x := range values {
		for _, a := range flags {
			add(x, a)
		}
	}
	supported := []int64{1, 2, 4, 8}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			a := supported[i%len(supported)]
			x := int64(random.Uint64() & math.MaxInt64)
			switch i % 5 {
			case 1:
				x = math.MaxInt64 - int64(random.IntN(32))
			case 2:
				x = -1 - x
			case 3:
				a = int64(random.Uint64())
			case 4:
				x = int64(random.IntN(64))
			}
			add(x, a)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
