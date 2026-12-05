package sync

import "unsafe"

func GoLeanPoolGet(private, slow any, shared []int, newValue int) (any, any, []int, int) {
	local := poolLocal{}
	local.private = private
	for i := len(shared) - 1; i >= 0; i-- {
		local.shared.pushHead(shared[i])
	}
	victim := poolLocal{}
	victim.private = slow
	// The caller sets GOMAXPROCS to one.
	pool := Pool{local: unsafe.Pointer(&local), localSize: 1, victim: unsafe.Pointer(&victim), victimSize: 1}
	calls := 0
	if newValue >= 0 {
		pool.New = func() any {
			calls++
			if newValue == 0 {
				return nil
			}
			return newValue
		}
	}
	value := pool.Get()
	var rest []int
	for {
		item, ok := local.shared.popHead()
		if !ok {
			break
		}
		rest = append(rest, item.(int))
	}
	return value, local.private, rest, calls
}
