package sync

import "unsafe"

func GoLeanPoolDequeuePop(head, tail uint32, capacity int, nilPayload, fromTail bool) (bool, uint32, uint32, any, bool) {
	queue := poolDequeue{vals: make([]eface, capacity)}
	queue.headTail.Store(queue.pack(head, tail))
	removed := head - 1
	pop := queue.popHead
	if fromTail {
		removed = tail
		pop = queue.popTail
	}
	for cursor := tail; cursor != head; cursor++ {
		slot := &queue.vals[cursor%uint32(capacity)]
		var value any = 9
		if cursor == removed {
			value = 7
			if nilPayload {
				value = dequeueNil(nil)
			}
		}
		*(*any)(unsafe.Pointer(slot)) = value
	}
	value, ok := pop()
	next, afterTail := queue.unpack(queue.headTail.Load())
	for index, slot := range queue.vals {
		var want any
		for cursor := tail; cursor != head; cursor++ {
			if cursor != removed && cursor%uint32(capacity) == uint32(index) {
				want = 9
			}
		}
		if *(*any)(unsafe.Pointer(&slot)) != want || (want == nil && (slot.typ != nil || slot.val != nil)) {
			return ok, next, afterTail, value, false
		}
	}
	return ok, next, afterTail, value, true
}
