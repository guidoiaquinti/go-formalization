package reflect

//go:noinline
func (v *Value) GoLeanControlPointer() string { return valueMethodName() }

//go:noinline
func (v Value) GoLeanControlViaPointer() string { return (&v).GoLeanControlPointer() }

//go:noinline
func GoLeanControlPrivateOnly(v Value) string { return v.goleanLowerReflectName() }
