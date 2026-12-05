package sync

func GoLeanHashTrieInit(profile int, slow bool) bool {
	var m HashTrieMap[int, []int]
	if profile != 0 {
		m.initSlow()
	}
	if profile == 2 {
		m.Store(7, []int{42})
	}
	initialize := m.init
	if slow {
		initialize = m.initSlow
	}
	old, seed := m.root.Load(), m.seed
	initialize()
	root := m.root.Load()
	if m.inited.Load() != 1 || root == nil || root.parent != nil || m.keyHash == nil || m.valEqual != nil ||
		(profile != 0 && (root != old || m.seed != seed)) || root.empty() != (profile != 2) {
		return false
	}
	seed = m.seed
	initialize()
	if m.root.Load() != root || m.seed != seed || m.inited.Load() != 1 {
		return false
	}
	if !m.initMu.TryLock() {
		return false
	}
	m.initMu.Unlock()
	value, found := m.Load(7)
	if profile == 2 {
		return found && len(value) == 1 && value[0] == 42
	}
	return !found && value == nil
}
