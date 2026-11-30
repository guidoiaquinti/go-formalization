import GoLean.Go.Constant.FractionParts

namespace GoLean.Go.Constant

/-- Binary64 construction in Go 1.27.0 go/constant/value.go:410–418.
    All finite binary64 exponents fall inside the rational threshold. -/
def makeFloat64 (word : BitVec 64) : Option FractionTerms :=
  let exponent := word.toNat / 2^52 % 2048
  let fraction := word.toNat % 2^52
  if exponent = 2047 then none
  else if exponent = 0 && fraction = 0 then some ⟨0, 1⟩
  else
    let mantissa := if exponent = 0 then fraction else 2^52 + fraction
    let shift : Int := if exponent = 0 then -1074 else Int.ofNat exponent - 1075
    let numerator := mantissa * 2 ^ shift.toNat
    let denominator := 2 ^ (-shift).toNat
    let factor := numerator.gcd denominator
    let n := Int.ofNat (numerator / factor)
    let signed := if word.toNat.testBit 63 then -n else n
    some ⟨signed, denominator / factor⟩

theorem makeFloat64_infinity : makeFloat64 0x7ff0000000000000 = none := rfl

theorem makeFloat64_signed_zero :
    makeFloat64 0x8000000000000000 = some ⟨0, 1⟩ := rfl

theorem makeFloat64_three_halves : makeFloat64 0x3ff8000000000000 = some ⟨3, 2⟩ := rfl

end GoLean.Go.Constant
