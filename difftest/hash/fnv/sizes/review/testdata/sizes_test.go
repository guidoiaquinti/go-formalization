package fnv

import (
	"hash"
	"testing"
)

func TestGoLeanReviewSizes(t *testing.T) {
	high32, high32a := sum32(^uint32(0)), sum32a(^uint32(0))
	high64, high64a := sum64(^uint64(0)), sum64a(^uint64(0))
	high128, high128a := sum128{^uint64(0), 0x8000000000000000}, sum128a{^uint64(0), 0x8000000000000000}
	for _, test := range []struct {
		name      string
		receivers [3]hash.Hash
		size      int
	}{
		{"sum32", [3]hash.Hash{(*sum32)(nil), new(sum32), &high32}, 4},
		{"sum32a", [3]hash.Hash{(*sum32a)(nil), new(sum32a), &high32a}, 4},
		{"sum64", [3]hash.Hash{(*sum64)(nil), new(sum64), &high64}, 8},
		{"sum64a", [3]hash.Hash{(*sum64a)(nil), new(sum64a), &high64a}, 8},
		{"sum128", [3]hash.Hash{(*sum128)(nil), new(sum128), &high128}, 16},
		{"sum128a", [3]hash.Hash{(*sum128a)(nil), new(sum128a), &high128a}, 16},
	} {
		t.Run(test.name, func(t *testing.T) {
			for i, receiver := range test.receivers {
				if size := receiver.Size(); size != test.size {
					t.Fatalf("profile %d Size = %d, want %d", i, size, test.size)
				}
				if blockSize := receiver.BlockSize(); blockSize != 1 {
					t.Fatalf("profile %d BlockSize = %d, want 1", i, blockSize)
				}
			}
		})
	}
}
