package sync

func goLeanPopChain(tags []int) (*poolChain, []poolChainElt) {
	chain := new(poolChain)
	nodes := make([]poolChainElt, len(tags))
	if len(nodes) > 0 {
		chain.head = &nodes[0]
		chain.tail.Store(&nodes[len(nodes)-1])
	}
	for i, tag := range tags {
		node := &nodes[i]
		node.vals = make([]eface, 2)
		if i+1 < len(nodes) {
			node.prev.Store(&nodes[i+1])
			nodes[i+1].next.Store(node)
		}
		if tag == 1 {
			node.pushHead(nil)
		} else if tag != 0 {
			node.pushHead(tag)
		}
	}
	return chain, nodes
}

func GoLeanPoolChainPopHead(tags []int) (any, bool, int) {
	chain, nodes := goLeanPopChain(tags)
	value, ok := chain.popHead()
	removed := -1
	for i, tag := range tags {
		head, tail := nodes[i].unpack(nodes[i].headTail.Load())
		if tag != 0 && head == tail {
			if removed != -1 {
				return value, ok, -2
			}
			removed = i
		}
	}
	return value, ok, removed
}

func GoLeanPoolChainPopTail(tags []int) (any, bool, int, bool) {
	chain, nodes := goLeanPopChain(tags)
	value, ok := chain.popTail()
	tail := chain.tail.Load()
	for i := range nodes {
		if tail == &nodes[i] {
			return value, ok, len(nodes) - 1 - i, tail.prev.Load() == nil
		}
	}
	return value, ok, 0, len(nodes) == 0 && tail == nil
}
