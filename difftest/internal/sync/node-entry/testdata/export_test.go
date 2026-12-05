package sync

func GoLeanNodeEntry(kind int) (matches bool, raised any) {
	defer func() { raised = recover() }()
	var header *node[int, string]
	want := newEntryNode(42, "payload")
	switch kind {
	case 1:
		header = &want.node
	case 2:
		header = &newIndirectNode[int, string](nil).node
	}
	got := header.entry()
	return got == want && got.key == 42 && got.value == "payload", nil
}

func GoLeanNodeIndirect(kind int) (matches bool, raised any) {
	defer func() { raised = recover() }()
	parent := newIndirectNode[int, string](nil)
	want := newIndirectNode(parent)
	var header *node[int, string]
	switch kind {
	case 1:
		header = &newEntryNode(42, "payload").node
	case 2:
		header = &want.node
	}
	got := header.indirect()
	return got == want && got.parent == parent, nil
}
