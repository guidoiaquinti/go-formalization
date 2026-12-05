package sync

func GoLeanPoolDequeuePack(head, tail uint32) (uint64, uint64) {
	var zero poolDequeue
	var nilReceiver *poolDequeue
	return zero.pack(head, tail), nilReceiver.pack(head, tail)
}

func GoLeanPoolDequeueUnpack(word uint64) ([2]uint32, [2]uint32) {
	var zero poolDequeue
	var nilReceiver *poolDequeue
	head, tail := zero.unpack(word)
	nilHead, nilTail := nilReceiver.unpack(word)
	return [2]uint32{head, tail}, [2]uint32{nilHead, nilTail}
}
