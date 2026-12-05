package tar

import "testing"

func TestGoLeanReviewSparseAppendCap(t *testing.T) {
	const ceiling = 1 << 20
	previous := sparseEntry{Offset: 3, Length: 1}
	accepted := sparseEntry{Offset: 7, Length: 2}
	rejected := sparseEntry{Offset: 11, Length: 3}
	backing := make(sparseDatas, ceiling+1)
	backing[ceiling-2] = previous
	input := backing[:ceiling-1]
	full, err := appendSparseEntry(input, accepted)
	if err != nil || len(full) != ceiling || &full[0] != &backing[0] ||
		full[ceiling-2] != previous || full[ceiling-1] != accepted {
		t.Fatalf("last permitted append returned length %d and error %v", len(full), err)
	}
	got, err := appendSparseEntry(full, rejected)
	if got != nil || err != errSparseTooLong ||
		backing[ceiling-1] != accepted || backing[ceiling] != (sparseEntry{}) {
		t.Fatalf("append at cap returned length %d and error %v or changed the backing storage", len(got), err)
	}
}
