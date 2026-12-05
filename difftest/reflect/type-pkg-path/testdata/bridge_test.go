package reflect

func GoLeanPkgPathMetadata(t Type) (named bool, present bool, path string) {
	r := toRType(t.common())
	u := r.uncommon()
	if u == nil {
		return r.t.HasName(), false, ""
	}
	return r.t.HasName(), true, r.nameOff(u.PkgPath).Name()
}
