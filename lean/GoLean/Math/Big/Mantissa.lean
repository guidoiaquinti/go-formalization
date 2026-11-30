namespace GoLean.Math.Big.Mantissa

/-- Go 1.27.0 math/big/float.go:192–197. -/
def makeAcc (above : Bool) : Int := if above then 1 else -1

/-- Go 1.27.0 math/big/float.go:584–596. The input has a nonzero
    highest stored word. It is shifted in place without changing length. -/
def fnorm (width length magnitude : Nat) : Nat × Nat :=
  let shift := width*length - (magnitude.log2+1)
  (magnitude*2^shift,shift)

private def leftWindow (n pos value : Nat) : Nat :=
  value / 2^(pos-n) * 2^(n-pos)

/-- Go 1.27.0 math/big/float.go:697–712. -/
def msb32 (width length magnitude : Nat) : Nat :=
  leftWindow 32 (width*length) magnitude

/-- Go 1.27.0 math/big/float.go:714–734. -/
def msb64 (width length magnitude : Nat) : Nat :=
  leftWindow 64 (width*length) magnitude

theorem makeAcc_false : makeAcc false = -1 := rfl
theorem fnorm_word : fnorm 64 1 1 = (2^63,63) := rfl
theorem msb32_top : msb32 64 1 (2^63+1) = 2^31 := rfl
theorem msb64_one_32bit_word : msb64 32 1 (2^31+1) = 2^63+2^32 := rfl

end GoLean.Math.Big.Mantissa
