package jpeg

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanJPEGDCTMath(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_DCT_MATH_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		var x0, x1, cosine, sine, lean0, lean1 int32
		var x uint64
		var bits int
		var leanConstant string
		if _, err := fmt.Sscan(scanner.Text(), &x0, &x1, &cosine, &sine, &x, &bits,
			&lean0, &lean1, &leanConstant); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		g0, g1 := dctBox(x0, x1, cosine, sine)
		want0 := x0*cosine + x1*sine
		want1 := x1*cosine - x0*sine
		if g0 != want0 || g1 != want1 || lean0 != want0 || lean1 != want1 {
			t.Fatalf("case %d (%s): Go (%d,%d), expected (%d,%d)", i, scanner.Text(), g0, g1, want0, want1)
		}
		if got := observeDCTConstant(x, bits); got != leanConstant {
			t.Fatalf("case %d (%s): Go constant %s, Lean %s", i, scanner.Text(), got, leanConstant)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

func observeDCTConstant(x uint64, bits int) (result string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err, ok := recovered.(runtime.Error)
			if !ok || err.Error() != "runtime error: negative shift amount" {
				panic(recovered)
			}
			result = "panic"
		}
	}()
	return fmt.Sprint(c(x, bits))
}
