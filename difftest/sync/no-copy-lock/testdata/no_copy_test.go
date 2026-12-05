package sync_test

import (
	"sync"
	"testing"
)

func TestGoLeanNoCopyMethods(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		sync.GoLeanNoCopyMethods(false)
	})
	t.Run("present", func(t *testing.T) {
		sync.GoLeanNoCopyMethods(true)
	})
}
