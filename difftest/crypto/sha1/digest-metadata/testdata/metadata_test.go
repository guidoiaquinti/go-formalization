package sha1

import "testing"

func TestGoLeanDigestMetadata(t *testing.T) {
	check := func(state string, d *digest) {
		t.Helper()
		if size, block := d.Size(), d.BlockSize(); size != 160/8 || block != 512/8 {
			t.Errorf("%s: size %d and block size %d, expected 20 and 64", state, size, block)
		}
	}
	var d digest
	check("nil", nil)
	check("zero value", &d)
	d.Reset()
	check("reset", &d)
	for _, size := range []int{63, 64, 65} {
		d.Reset()
		if n, err := d.Write(make([]byte, size)); err != nil || n != size {
			t.Fatalf("write %d: wrote %d, error %v", size, n, err)
		}
		check("after write", &d)
	}
}
