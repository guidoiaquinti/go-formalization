package sync

import "unsafe"

func GoLeanEntrySwap(size, key, value, mode int) bool {
	original := make([]*entry[int, int], size)
	var head *entry[int, int]
	for i := size - 1; i >= 0; i-- {
		next := newEntryNode(i, i*21)
		next.overflow.Store(head)
		original[i] = next
		head = next
	}
	// The production caller holds the parent lock. This fixture owns the
	// entire unpublished chain and has no competing access.
	matches := key < size && mode != 2 && mode != 5
	deleting := mode >= 3
	var updated *entry[int, int]
	var swapped bool
	if mode == 0 || mode == 3 {
		var previous int
		if mode == 3 {
			previous, updated, swapped = head.loadAndDelete(key)
		} else {
			updated, previous, swapped = head.swap(key, value)
		}
		wantPrevious := 0
		if matches {
			wantPrevious = key * 21
		}
		if previous != wantPrevious {
			return false
		}
	} else {
		calls := 0
		old := key * 21
		if mode == 2 || mode == 5 {
			old++
		}
		equal := func(a, b unsafe.Pointer) bool {
			calls++
			return *(*int)(a) == *(*int)(b)
		}
		if deleting {
			updated, swapped = head.compareAndDelete(key, old, equal)
		} else {
			updated, swapped = head.compareAndSwap(key, old, value, equal)
		}
		if (key < size && calls != 1) || (key >= size && calls != 0) {
			return false
		}
	}
	if swapped != matches {
		return false
	}
	for i := range size {
		if deleting && matches && i == key {
			continue
		}
		wantValue := i * 21
		if matches && i == key {
			wantValue = value
		}
		if updated == nil || updated.key != i || updated.value != wantValue ||
			(updated == original[i]) != (!matches || i != key) {
			return false
		}
		updated = updated.overflow.Load()
	}
	return updated == nil
}
