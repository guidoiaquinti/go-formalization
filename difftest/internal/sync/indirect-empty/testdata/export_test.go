package sync

func GoLeanIndirectEmpty(mask uint16) bool {
	root := newIndirectNode[int, int](nil)
	entry := newEntryNode(0, 0)
	child := newIndirectNode(root)
	for i := range root.children {
		if mask&(1<<i) != 0 {
			if i%2 == 0 {
				root.children[i].Store(&entry.node)
			} else {
				root.children[i].Store(&child.node)
			}
		}
	}
	return root.empty()
}
