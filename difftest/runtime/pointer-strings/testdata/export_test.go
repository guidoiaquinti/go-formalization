package runtime

import "unsafe"

type GoLeanPointerStringsReceipt struct {
	Terminated, Syscall, View, Sized, Bytes string
	Length                                  int
	Aliases, Rejected                       bool
}

func GoLeanPointerStrings(input []byte, present, crossPage bool, explicit, length int) (result GoLeanPointerStringsReceipt) {
	var ptr *byte
	if present {
		if crossPage {
			storage := make([]byte, 4096+len(input)+16)
			offset := (4092 - int(uintptr(unsafe.Pointer(unsafe.SliceData(storage)))%4096) + 4096) % 4096
			copy(storage[offset:], input)
			input = storage[offset : offset+len(input)]
		}
		ptr = unsafe.SliceData(input)
	}
	result.Length = findnull(ptr)
	a, b, view := gostring(ptr), internal_syscall_gostring(ptr), gostringnocopy(ptr)
	sized := gostringn(ptr, explicit)
	for _, text := range []string{a, b, sized} {
		if len(text) != 0 && unsafe.StringData(text) == ptr {
			panic("copying string conversion aliases its source")
		}
	}
	result.Aliases = len(view) != 0 && unsafe.StringData(view) == ptr
	result.Terminated, result.Syscall, result.View, result.Sized = a, b, string(append([]byte(nil), view...)), sized
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				if recovered != errorString("gobytes: length out of range") {
					panic(recovered)
				}
				result.Rejected = true
			}
		}()
		buffer := gobytes(ptr, length)
		if buffer == nil || len(buffer) != length || cap(buffer) != length ||
			len(buffer) != 0 && unsafe.SliceData(buffer) == ptr {
			panic("invalid exact-copy byte slice")
		}
		result.Bytes = string(buffer)
	}()
	return
}

func GoLeanPointerWideStrings(source []uint16, present bool) (int, string) {
	ptr := unsafe.SliceData(source)
	var measured *uint16
	if present {
		measured = ptr
	}
	return findnullw(measured), gostringw(ptr)
}
