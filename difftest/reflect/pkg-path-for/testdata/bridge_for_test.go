package reflect

func GoLeanPkgPathFor(t Type) string {
	if t == nil {
		return pkgPathFor(nil)
	}
	return pkgPathFor(t.common())
}
