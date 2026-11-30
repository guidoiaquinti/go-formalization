package main

import (
	"bytes"
	"crypto/subtle"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Flag       bool
	ByteX      byte
	ByteY      byte
	IntX, IntY int32
	LessX      int
	LessY      int
	X, Y       int
	Want       string
}

func bit(flag bool) int {
	if flag {
		return 1
	}
	return 0
}

func expected(c fixture) string {
	selected := c.Y
	if c.Flag {
		selected = c.X
	}
	return fmt.Sprintf("%d %d %d %d %d", bit(c.Flag), bit(c.ByteX == c.ByteY),
		bit(c.IntX == c.IntY), bit(c.LessX <= c.LessY), selected)
}

func observe(f func() int) (out string) {
	defer func() {
		if issue := recover(); issue != nil {
			if issue != "unreachable; must be intrinsicified" {
				panic(issue)
			}
			out = "panic"
		}
	}()
	return strconv.Itoa(f())
}

func main() {
	fallback := check.SourceFallback()
	var cases []fixture
	for x := range 256 {
		for y := range 256 {
			cases = append(cases, fixture{
				Flag: (x+y)%2 == 0, ByteX: byte(x), ByteY: byte(y), IntX: int32(x) - 128, IntY: int32(y) - 128,
				LessX: x, LessY: y, X: -x, Y: y,
			})
		}
	}
	for _, x := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		for _, y := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
			for _, flag := range []bool{false, true} {
				cases = append(cases, fixture{Flag: flag, IntX: math.MinInt32, IntY: math.MaxInt32,
					LessX: math.MaxInt32, LessY: 0, X: x, Y: y})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{
				Flag: random.Intn(2) == 1, ByteX: byte(random.Uint32()), ByteY: byte(random.Uint32()), IntX: int32(random.Uint32()),
				IntY: int32(random.Uint32()), LessX: int(random.Int31()), LessY: int(random.Int31()),
				X: int(random.Uint64()), Y: int(random.Uint64()),
			}
			if i%4 == 0 {
				c.IntY, c.LessY = c.IntX, c.LessX
			}
			cases = append(cases, c)
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, strconv.IntSize, bit(fallback), bit(c.Flag), c.ByteX, c.ByteY,
			c.IntX, c.IntY, c.LessX, c.LessY, c.X, c.Y)
	}
	file, err := os.CreateTemp("", "golean-crypto-subtle-scalars")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)

	for i, lean := range check.LeanRows("godiff-crypto-subtle-scalars", len(cases), &input) {
		c := cases[i]
		want := expected(c)
		wantPublic := strings.SplitN(want, " ", 2)[1]
		if fallback {
			want, wantPublic = "panic panic panic panic panic", "panic panic panic panic"
		}
		public := strings.Join([]string{
			observe(func() int { return subtle.ConstantTimeByteEq(c.ByteX, c.ByteY) }),
			observe(func() int { return subtle.ConstantTimeEq(c.IntX, c.IntY) }),
			observe(func() int { return subtle.ConstantTimeLessOrEq(c.LessX, c.LessY) }),
			observe(func() int { return subtle.ConstantTimeSelect(bit(c.Flag), c.X, c.Y) }),
		}, " ")
		if lean != want || public != wantPublic {
			log.Fatalf("case %+v, source %t: Lean %q, Go public %q, want Lean %q and Go public %q",
				c, fallback, lean, public, want, wantPublic)
		}
		c.Want = want
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_SUBTLE_SCALARS", file.Name()))
	test := check.TestInPackage
	if fallback {
		test = check.TestInPackageWithoutIntrinsics
	}
	must(test("crypto/internal/constanttime", "TestGoLeanSubtleScalars",
		"difftest/crypto/subtle/scalars/testdata/scalars_test.go"))
	fmt.Printf("%d scalar cases agree, including %d boundaries and seeds 17, 2718, 65537 (intrinsics disabled: %t)\n",
		len(cases), fixed, fallback)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
