package sync

func GoLeanHashTrieInitialized(m *HashTrieMap[int, int]) bool {
	return m.inited.Load() == 1
}
