package sync

import "unsafe"

func GoLeanPoolGetSlow(pid int, a, b int, size int, c, d, private int) (int, bool, bool) {
	var primary, victim [2]poolLocal
	for i, tag := range []int{a, b, c, d} {
		local := &primary[i%2]
		if i >= 2 {
			local = &victim[i%2]
		}
		switch tag {
		case 0:
		case 1:
			local.shared.pushHead(nil)
		default:
			local.shared.pushHead(tag)
		}
	}
	if private != 0 && pid < size {
		victim[pid].private = private
	}
	pool := Pool{
		local: unsafe.Pointer(&primary[0]), localSize: uintptr(len(primary)),
		victim: unsafe.Pointer(&victim[0]), victimSize: uintptr(size),
	}
	result := pool.getSlow(pid)
	value := 0
	if result != nil {
		value = result.(int)
	}
	cleared := private != 0 && pid < size && victim[pid].private == nil
	return value, cleared, pool.victimSize != uintptr(size)
}
