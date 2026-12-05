package sync

import "unsafe"

func GoLeanPoolPut(value, private any, shared []any) (any, []any) {
	local := poolLocal{}
	local.private = private
	for i := len(shared) - 1; i >= 0; i-- {
		local.shared.pushHead(shared[i])
	}
	// GOMAXPROCS is one in the caller, so pin always selects this local.
	pool := Pool{local: unsafe.Pointer(&local), localSize: 1}
	pool.Put(value)
	var items []any
	for {
		item, ok := local.shared.popHead()
		if !ok {
			break
		}
		items = append(items, item)
	}
	return local.private, items
}
