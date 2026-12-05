package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var normal = [...]string{
	"index out of range [%s] with length %d",
	"slice bounds out of range [:%s] with length %d",
	"slice bounds out of range [:%s] with capacity %d",
	"slice bounds out of range [%s:%d]",
	"slice bounds out of range [::%s] with length %d",
	"slice bounds out of range [::%s] with capacity %d",
	"slice bounds out of range [:%s:%d]",
	"slice bounds out of range [%s:%d:]",
}

var negative = [...]string{
	"index out of range [%s]",
	"slice bounds out of range [:%s]",
	"slice bounds out of range [:%s]",
	"slice bounds out of range [%s:]",
	"slice bounds out of range [::%s]",
	"slice bounds out of range [::%s]",
	"slice bounds out of range [:%s:]",
	"slice bounds out of range [%s::]",
}

func run() error {
	vectors, err := os.CreateTemp("", "golean-runtime-bounds-format-")
	if err != nil {
		return err
	}
	defer os.Remove(vectors.Name())
	defer vectors.Close()
	encoder := json.NewEncoder(vectors)
	var input strings.Builder
	var rows, wants []string
	add := func(row, want string) {
		fmt.Fprintln(&input, row)
		rows = append(rows, row)
		wants = append(wants, want)
	}
	number := func(value int64, signed bool) string {
		if signed {
			return strconv.FormatInt(value, 10)
		}
		return strconv.FormatUint(uint64(value), 10)
	}
	decimal := func(prefix string, value int64, signed bool) {
		add(fmt.Sprintf("d|%s|%d|%t", prefix, value, signed), prefix+number(value, signed))
	}
	bounds := func(kind string, code int, x int64, y int, signed bool) {
		digits := number(x, signed)
		var message string
		switch {
		case code == 8:
			message = fmt.Sprintf("cannot convert slice with length %d to array or pointer to array with length %s", y, digits)
		case signed && x < 0:
			message = fmt.Sprintf(negative[code], digits)
		default:
			message = fmt.Sprintf(normal[code], digits, y)
		}
		add(fmt.Sprintf("%s|%d|%d|%d|%t", kind, code, x, y, signed), "runtime error: "+message+"|returned")
	}

	prefixes := []string{"", "-", "prefix café "}
	for _, signed := range []bool{false, true} {
		for _, prefix := range prefixes {
			for _, value := range []int64{math.MinInt64, math.MinInt64 + 1, -101, -10, -9, -1, 0, 1, 9, 10, 99, 100, math.MaxInt64} {
				decimal(prefix, value, signed)
			}
		}
	}
	for code := range len(normal) {
		for _, x := range []int64{math.MinInt64, -1, 0, 3, math.MaxInt64} {
			bounds("b", code, x, 2, true)
			bounds("b", code, x, 2, false)
		}
	}
	bounds("b", 8, 3, 2, true)
	for _, code := range []int{0, 1, 2, 3, 5, 6, 7} {
		bounds("p", code, -1, 2, true)
		bounds("p", code, 3, 2, true)
	}
	bounds("p", 8, 3, 2, true)
	for _, message := range []string{"", "fault", " café ", "runtime error: text"} {
		add("m|"+message, "returned")
		for _, addr := range []uintptr{0, 1, 4096, ^uintptr(0)} {
			add(fmt.Sprintf("a|%s|%d", message, addr), fmt.Sprintf("%d|runtime error: %s|returned", addr, message))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			decimal(prefixes[rng.IntN(len(prefixes))], int64(rng.Uint64()), rng.IntN(2) == 1)
		}
	}
	for i, row := range rows {
		if err := encoder.Encode([2]string{row, wants[i]}); err != nil {
			return err
		}
	}
	if err := vectors.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_BOUNDS_VECTORS", vectors.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_BOUNDS_VECTORS")
	const dir = "difftest/runtime/bounds-format/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanBoundsFormat", dir+"export_test.go", dir+"bounds_format_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-bounds-format", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("%s: Lean = %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic and seeded bounds-format rows.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
