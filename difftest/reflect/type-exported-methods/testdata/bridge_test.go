package reflect

// GoLeanRtypeExportedMethods observes the genuine method table without mutating it.
func GoLeanRtypeExportedMethods(t Type) (uncommon, absent, aliases bool, capacity int, all, exported []string, positions []int) {
	r := t.(*rtype)
	got := r.exportedMethods()
	absent = got == nil
	capacity = cap(got)
	ut := r.uncommon()
	if ut == nil {
		return
	}
	uncommon = true
	table := ut.Methods()
	aliases = len(got) > 0 && len(table) > 0 && &got[0] == &table[0]
	for _, entry := range table {
		all = append(all, r.nameOff(entry.Name).Name())
	}
	for i := range got {
		exported = append(exported, r.nameOff(got[i].Name).Name())
		position := 0
		for j := range table {
			if &got[i] == &table[j] && got[i] == table[j] {
				position = j + 1
				break
			}
		}
		positions = append(positions, position)
	}
	return
}
