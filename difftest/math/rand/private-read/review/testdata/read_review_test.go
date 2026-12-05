package rand_test

import (
	"math/rand"
	"testing"
)

func TestGoLeanPrivateReadReview(t *testing.T) {
	baseline, earlyCommit, rollback, signed, nilPointers := rand.GoLeanReviewPrivateRead()
	if !baseline || earlyCommit || rollback || !signed || !nilPointers {
		t.Fatalf("read correct=%t earlyCommit=%t rollback=%t signed=%t nilPointers=%t",
			baseline, earlyCommit, rollback, signed, nilPointers)
	}
}
