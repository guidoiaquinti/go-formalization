package jpeg

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanJPEGIsRGB(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_IS_RGB_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		var d decoder
		var jfif, adobe int
		var lean bool
		if _, err := fmt.Sscan(scanner.Text(), &jfif, &adobe, &d.adobeTransform,
			&d.comp[0].c, &d.comp[1].c, &d.comp[2].c, &lean); err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		d.jfif, d.adobeTransformValid = jfif == 1, adobe == 1
		ids := string([]byte{d.comp[0].c, d.comp[1].c, d.comp[2].c})
		want := !d.jfif && ((d.adobeTransformValid && d.adobeTransform == 0) || ids == "RGB")
		if got := d.isRGB(); got != want || lean != want {
			t.Fatalf("case %d (%s): Go %v, Lean %v, expected %v", i, scanner.Text(), got, lean, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
