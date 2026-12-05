package sync

func GoLeanHashTrieClear(initialized bool, subset int) bool {
	var m HashTrieMap[int, []int]
	if initialized {
		m.init()
	}
	for key := range 5 {
		if subset&(1<<key) != 0 {
			m.Store(key, []int{key})
		}
	}
	old, seed := m.root.Load(), m.seed
	m.Clear()
	root := m.root.Load()
	if m.inited.Load() != 1 || root == nil || root == old || root.parent != nil || !root.empty() ||
		(initialized && m.seed != seed) {
		return false
	}
	seed = m.seed
	m.Clear()
	again := m.root.Load()
	if again == nil || again == root || again.parent != nil || !again.empty() || m.seed != seed {
		return false
	}
	for key := range 5 {
		if _, found := m.Load(key); found {
			return false
		}
	}
	m.Store(1, []int{42})
	value, ok := m.Load(1)
	return ok && len(value) == 1 && value[0] == 42
}
