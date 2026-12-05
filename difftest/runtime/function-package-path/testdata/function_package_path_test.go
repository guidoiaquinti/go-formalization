package runtime_test

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"math/bits"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func packagePathPlain()          {}
func packagePathÉ()              {}
func packagePathGeneric[T any]() {}

type PackagePathProbe[T any] struct{ Value T }

func (PackagePathProbe[T]) ValueMethod()    {}
func (*PackagePathProbe[T]) PointerMethod() {}

func TestGoLeanFunctionPackagePath(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_RUNTIME_FUNCTION_PACKAGE_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	encode := func(value string) string {
		digits := make([]string, len(value))
		for i := range len(value) {
			digits[i] = strconv.Itoa(int(value[i]))
		}
		return strings.Join(digits, ",")
	}
	for _, witness := range []struct {
		fn   any
		want string
	}{
		{packagePathPlain, "runtime_test"},
		{packagePathÉ, "runtime_test"},
		{packagePathGeneric[int], "runtime_test"},
		{PackagePathProbe[int].ValueMethod, "runtime_test"},
		{(*PackagePathProbe[int]).PointerMethod, "runtime_test"},
		{PackagePathProbe[int]{}.ValueMethod, "runtime_test"},
		{runtime.NumGoroutine, "runtime"},
		{strings.ReplaceAll, "strings"},
		{hex.EncodeToString, "encoding/hex"},
		{fnv.New64, "hash/fnv"},
		{bits.OnesCount, "math/bits"},
		{filepath.Join, "path/filepath"},
	} {
		pc := reflect.ValueOf(witness.fn).Pointer()
		name, path, raised := runtime.GoLeanFunctionPackagePath(pc)
		if raised != nil || path != witness.want {
			t.Fatalf("funcpkgpath(%q) = %q, panic %v, want %q", name, path, raised, witness.want)
		}
		start := max(strings.LastIndexByte(name, '/'), 0)
		dot := strings.IndexByte(name[start:], '.')
		if dot < 0 || name[:start+dot] != witness.want {
			t.Fatalf("normalized metadata %q does not contain expected package %q", name, witness.want)
		}
		fmt.Fprintf(rows, "%d", len(name))
		for i := range len(name) {
			fmt.Fprintf(rows, " %d", name[i])
		}
		fmt.Fprintf(rows, "|path:%s\n", encode(path))
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
