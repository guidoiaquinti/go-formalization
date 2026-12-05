package types

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanUnifyModeString(t *testing.T) {
	if assign != 1 || exact != 2 {
		t.Fatal("declared mode values changed")
	}
	var rows strings.Builder
	record := func(mode uint) {
		fmt.Fprintf(&rows, "%d|%s\n", mode, unifyMode(mode).String())
	}
	for mode := range uint(1 << 16) {
		record(mode)
	}
	for shift := range strconv.IntSize {
		bit := uint(1) << shift
		record(bit - 1)
		record(bit)
		record(bit + 1)
	}
	record(^uint(0))
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			record(uint(random.Uint64()))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_UNIFY_MODE_STRING_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
