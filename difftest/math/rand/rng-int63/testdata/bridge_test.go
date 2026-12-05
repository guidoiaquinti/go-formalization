package rand

import (
	"fmt"
	"math/bits"
)

func GoLeanRNGInt63(tap, feed int, a, b, marker uint64) (view string, err error) {
	if tap < 0 {
		defer func() {
			if recover() != nil {
				view = "panic"
			}
		}()
		(*rngSource)(nil).Int63()
		return "", fmt.Errorf("nil receiver returned normally")
	}
	nextTap, nextFeed := (tap+606)%607, (feed+606)%607
	sentinel := (nextFeed + 1) % 607
	source := &rngSource{tap: tap, feed: feed}
	source.vec[sentinel] = int64(marker)
	source.vec[nextTap] = int64(a)
	source.vec[nextFeed] = int64(b)
	expected := source.vec
	word, _ := bits.Add64(uint64(expected[nextFeed]), uint64(expected[nextTap]), 0)
	expected[nextFeed] = int64(word)
	actual := source.Int63()
	if actual != int64(word%(1<<63)) || source.tap != nextTap || source.feed != nextFeed || source.vec != expected {
		return "", fmt.Errorf("incorrect cursors, modular sum or vector write")
	}
	return fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d", actual, source.tap, source.feed, len(source.vec),
		uint64(source.vec[nextTap]), uint64(source.vec[nextFeed]), uint64(source.vec[sentinel])), nil
}
