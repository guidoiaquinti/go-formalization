package reflect

import "unsafe"

type GoLeanInterfaceMethodEntry struct {
	Name, ExplicitPath string
	Exported           bool
	Type               Type
}

func GoLeanInterfaceMethodTable(t Type) (string, []GoLeanInterfaceMethodEntry) {
	descriptor := (*interfaceType)(unsafe.Pointer(t.(*rtype)))
	entries := make([]GoLeanInterfaceMethodEntry, 0, len(descriptor.Methods))
	for _, m := range descriptor.Methods {
		name := descriptor.nameOff(m.Name)
		entries = append(entries, GoLeanInterfaceMethodEntry{
			Name: name.Name(), ExplicitPath: pkgPath(name), Exported: name.IsExported(),
			Type: toType(descriptor.typeOff(m.Typ)),
		})
	}
	return descriptor.PkgPath.Name(), entries
}

func GoLeanInterfaceMethod(t Type, index int) Method {
	return (*interfaceType)(unsafe.Pointer(t.(*rtype))).Method(index)
}
