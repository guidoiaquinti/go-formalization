package reflect

import "unsafe"

func GoLeanNewName(name, tag string, exported, embedded bool) (raw []byte, fresh bool) {
	first := newName(name, tag, exported, embedded)
	second := newName(name, tag, exported, embedded)
	if first.Bytes == nil || second.Bytes == nil {
		panic("missing name bytes")
	}
	if first.Name() != name || first.Tag() != tag || first.IsExported() != exported ||
		first.IsEmbedded() != embedded || first.HasTag() != (tag != "") {
		panic("name metadata does not round-trip")
	}
	prefix, nameLength := first.ReadVarint(1)
	if nameLength != len(name) {
		panic("name length mismatch")
	}
	size := 1 + prefix + nameLength
	if first.HasTag() {
		tagPrefix, tagLength := first.ReadVarint(size)
		if tagLength != len(tag) {
			panic("tag length mismatch")
		}
		size += tagPrefix + tagLength
	}
	return append([]byte(nil), unsafe.Slice(first.Bytes, size)...), first.Bytes != second.Bytes
}
