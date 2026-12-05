package runtime

//go:nosplit
func GoLeanThreadLockSnapshot() (depth uint32, linked, clear bool, thread int64) {
	gp := getg()
	mp := gp.m
	return mp.lockedExt, gp.lockedm.ptr() == mp && mp.lockedg.ptr() == gp,
		gp.lockedm == 0 && mp.lockedg == 0 && mp.lockedInt == 0, mp.id
}
