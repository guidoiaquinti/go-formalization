package reflect

func GoLeanRtypeMethodByName(t Type, name string) (Method, bool) {
	return t.(*rtype).MethodByName(name)
}

func GoLeanRtypeMethodByNameTable(t Type) (bool, []string) {
	r := t.(*rtype)
	ut := r.uncommon()
	if ut == nil {
		return false, nil
	}
	methods := ut.ExportedMethods()
	names := make([]string, len(methods))
	for i, method := range methods {
		names[i] = r.nameOff(method.Name).Name()
	}
	return true, names
}
