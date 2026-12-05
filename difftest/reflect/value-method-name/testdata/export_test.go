package reflect

//go:noinline
func GoLeanNameDirect() string { return valueMethodName() }

//go:noinline
func (v Value) AGoLeanReflectName() string { return valueMethodName() }

//go:noinline
func (v Value) ZGoLeanReflectName() string { return valueMethodName() }

//go:noinline
func (v Value) ÉtageGoLeanReflectName() string { return valueMethodName() }

//go:noinline
func (v Value) goleanLowerReflectName() string { return valueMethodName() }

//go:noinline
func (v Value) GoLeanNameViaPrivate() string { return v.goleanLowerReflectName() }

//go:noinline
func (v Value) GoLeanNameViaUnicode() string { return v.ÉtageGoLeanReflectName() }

//go:noinline
func (v Value) GoLeanNameViaEligible() string { return v.ZGoLeanReflectName() }

//go:noinline
func goleanName1() string { return valueMethodName() }

//go:noinline
func goleanName2() string { return goleanName1() }

//go:noinline
func goleanName3() string { return goleanName2() }

//go:noinline
func goleanName4() string { return goleanName3() }

//go:noinline
func (v Value) GoLeanNameFifth() string { return goleanName3() }

//go:noinline
func (v Value) GoLeanNameSixth() string { return goleanName4() }
