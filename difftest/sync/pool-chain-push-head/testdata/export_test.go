package sync

func GoLeanPoolChainPushHead(count int, value any) (string, int, bool, bool) {
	var chain poolChain
	for i := range count {
		chain.pushHead(i)
	}
	oldHead, oldTail := chain.head, chain.tail.Load()
	chain.pushHead(value)
	head := chain.head
	tail := chain.tail.Load()
	var route string
	var linksOK bool
	switch {
	case oldHead == nil:
		route = "init"
		linksOK = tail == head && head.prev.Load() == nil && head.next.Load() == nil
	case oldHead == head:
		route = "reuse"
		linksOK = tail == oldTail && head.next.Load() == nil
	default:
		route = "grow"
		linksOK = tail == oldTail && head.prev.Load() == oldHead && oldHead.next.Load() == head && head.next.Load() == nil
	}
	got, ok := head.popHead()
	return route, len(head.vals), linksOK, ok && got == value
}
