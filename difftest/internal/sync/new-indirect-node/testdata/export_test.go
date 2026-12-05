package sync

func GoLeanNewIndirectNode(hasParent bool) bool {
	var parent *indirect[int, string]
	if hasParent {
		parent = new(indirect[int, string])
	}
	first := newIndirectNode(parent)
	second := newIndirectNode(parent)
	if first == nil || second == nil || first == second {
		return false
	}
	for _, node := range []*indirect[int, string]{first, second} {
		if node.parent != parent || node.isEntry || node.dead.Load() || len(node.children) != 16 {
			return false
		}
		for i := range node.children {
			if node.children[i].Load() != nil {
				return false
			}
		}
	}
	return true
}

func GoLeanNewEntryNode(key int, value []int) bool {
	first, second := newEntryNode(key, value), newEntryNode(key, value)
	if first == nil || second == nil || first == second {
		return false
	}
	for _, entry := range []*entry[int, []int]{first, second} {
		if entry.key != key || !entry.isEntry || entry.overflow.Load() != nil {
			return false
		}
		if value == nil {
			if entry.value != nil {
				return false
			}
		} else if len(entry.value) != len(value) || &entry.value[0] != &value[0] || entry.value[0] != 42 {
			return false
		}
	}
	return true
}
