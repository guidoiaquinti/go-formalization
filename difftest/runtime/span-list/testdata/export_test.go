package runtime

var goLeanSpanListHeads [3]mSpanList
var goLeanSpanListNodes [6]mspan

func GoLeanSpanList(op, list, span, variant uint8, left, right []uint8) (int, [4]uint8, [15]uint8) {
	heads := &goLeanSpanListHeads
	nodes := &goLeanSpanListNodes
	for i := range heads {
		heads[i].first, heads[i].last = nil, nil
	}
	for i := range nodes {
		nodes[i].next, nodes[i].prev, nodes[i].list = nil, nil, nil
	}
	for owner, order := range [2][]uint8{left, right} {
		head := &heads[owner+1]
		if len(order) != 0 {
			head.first = &nodes[order[0]]
			head.last = &nodes[order[len(order)-1]]
		}
		for i, id := range order {
			node := &nodes[id]
			if i > 0 {
				node.prev = &nodes[order[i-1]]
			}
			if i+1 < len(order) {
				node.next = &nodes[order[i+1]]
			}
			node.list = head
		}
	}
	switch variant {
	case 1:
		nodes[span].next = &nodes[5]
	case 2:
		nodes[span].prev = &nodes[5]
	case 3:
		heads[2].last = &nodes[5]
	}
	selected := &heads[list]
	node := &nodes[span]
	observation := -1
	switch op {
	case 0:
		selected.init()
	case 1:
		observation = 0
		if selected.isEmpty() {
			observation = 1
		}
	case 2:
		observation = 0
		if node.inList() {
			observation = 1
		}
	case 3:
		selected.insert(node)
	case 4:
		selected.insertBack(node)
	case 5:
		selected.remove(node)
	case 6:
		selected.takeAll(&heads[3-list])
	}
	id := func(node *mspan) uint8 {
		if node == nil {
			return 0
		}
		for i := 1; i < len(nodes); i++ {
			if node == &nodes[i] {
				return uint8(i)
			}
		}
		return 255
	}
	var header [4]uint8
	var links [15]uint8
	for i := 1; i < len(heads); i++ {
		header[(i-1)*2], header[(i-1)*2+1] = id(heads[i].first), id(heads[i].last)
	}
	for i := 1; i < len(nodes); i++ {
		node := &nodes[i]
		owner := uint8(255)
		switch node.list {
		case nil:
			owner = 0
		case &heads[1]:
			owner = 1
		case &heads[2]:
			owner = 2
		}
		j := (i - 1) * 3
		links[j], links[j+1], links[j+2] = id(node.next), id(node.prev), owner
	}
	return observation, header, links
}
