package sync

import "unsafe"

func GoLeanPoolDequeuePush(head, tail uint32, capacity int, occupied bool, value int) (bool, uint32, uint32, []int) {
	queue := poolDequeue{vals: make([]eface, capacity)}
	queue.headTail.Store(queue.pack(head, tail))
	index := int(head % uint32(capacity))
	if occupied {
		*(*any)(unsafe.Pointer(&queue.vals[index])) = 9
	}
	var input any
	if value != 0 {
		input = value
	}
	ok := queue.pushHead(input)
	next, afterTail := queue.unpack(queue.headTail.Load())
	stored := make([]int, capacity)
	for i := range queue.vals {
		switch x := (*(*any)(unsafe.Pointer(&queue.vals[i]))).(type) {
		case nil:
		case dequeueNil:
			stored[i] = 1
		case int:
			stored[i] = x
		default:
			stored[i] = -1
		}
	}
	return ok, next, afterTail, stored
}
