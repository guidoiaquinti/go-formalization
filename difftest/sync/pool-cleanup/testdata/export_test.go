package sync

import "slices"

func GoLeanPoolCacheState(pool *Pool) (local, victim any, localSize, victimSize uintptr, old, current bool) {
	allPoolsMu.Lock()
	defer allPoolsMu.Unlock()
	if pool.local != nil {
		local = indexLocal(pool.local, 0).private
	}
	if pool.victim != nil {
		victim = indexLocal(pool.victim, 0).private
	}
	return local, victim, pool.localSize, pool.victimSize, slices.Contains(oldPools, pool), slices.Contains(allPools, pool)
}
