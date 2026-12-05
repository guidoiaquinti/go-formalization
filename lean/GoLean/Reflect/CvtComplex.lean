import GoLean.Reflect.MakeComplex
import GoLean.Reflect.ValueAccessors

namespace GoLean.Reflect

private def cvtComponent (sourceKind sourceWord : Nat) (result : Option Nat) : Option Nat :=
  if sourceKind = 15 ∧ sourceWord % 2^31 > 0x7f800000 then none else result

/-- Go 1.27.0 reflect/value.go:3630–3632. Read the input with the
Complex accessor before storing in the destination. An original
binary32 NaN is compared by classification after widening. -/
def cvtComplex (readOnly : Bool) (sourceKind real imag size target : Nat) :
    Option MadeComplex := do
  let (r, i) ← valueComplex sourceKind real imag
  let result := makeComplex readOnly (BitVec.ofNat 64 r) (BitVec.ofNat 64 i) size target
  return { result with
    realWord := cvtComponent sourceKind real result.realWord
    imagWord := cvtComponent sourceKind imag result.imagWord }

theorem cvtComplex_components (readOnly : Bool) (sourceKind real imag size target r i : Nat)
    (read : valueComplex sourceKind real imag = some (r, i)) :
    cvtComplex readOnly sourceKind real imag size target =
      let result := makeComplex readOnly (BitVec.ofNat 64 r) (BitVec.ofNat 64 i) size target
      some ⟨ (if sourceKind = 15 ∧ 0x7f800000 < real % 2^31 then none else result.realWord),
        (if sourceKind = 15 ∧ 0x7f800000 < imag % 2^31 then none else result.imagWord),
        target, result.flags ⟩ := by
  simp [cvtComplex, read, cvtComponent, makeComplex]

/-- The binary64 image of one binary32 word. A binary32 subnormal
is normalized by moving its highest fraction bit into the implicit bit. -/
private def binary32ToBinary64 (word : Nat) : Nat :=
  let word := word % 2^32
  let sign := (word / 2^31) * 2^63
  let exponent := word / 2^23 % 256
  let fraction := word % 2^23
  if exponent == 0 then
    if fraction == 0 then sign
    else
      let highest := fraction.log2
      sign + (highest + 874) * 2^52 + (fraction - 2^highest) * 2^(52 - highest)
  else
    sign + (if exponent == 255 then 2047 else exponent + 896) * 2^52 + fraction * 2^29

private theorem readComplex64 (real imag : Nat) :
    valueComplex 15 real imag = some (binary32ToBinary64 real, binary32ToBinary64 imag) := by
  rfl

theorem cvtComplex_widen (readOnly : Bool) (real imag target : Nat) :
    cvtComplex readOnly 15 real imag 16 target =
      some ⟨ (if real % 2^31 > 0x7f800000 then none else
                some (binary32ToBinary64 real % 2^64)),
        (if imag % 2^31 > 0x7f800000 then none else
                some (binary32ToBinary64 imag % 2^64)),
        target, if readOnly then 176 else 144⟩ := by
  simp [cvtComplex, readComplex64, makeComplex_wide, cvtComponent]

theorem cvtComplex_complex64ToComplex64 (readOnly : Bool) (real imag target : Nat) :
    cvtComplex readOnly 15 real imag 8 target =
      some ⟨ (if real % 2^31 > 0x7f800000 then none else
                (makeFloat false (BitVec.ofNat 64 (binary32ToBinary64 real)) 4 0).word),
        (if imag % 2^31 > 0x7f800000 then none else
                (makeFloat false (BitVec.ofNat 64 (binary32ToBinary64 imag)) 4 0).word),
        target, if readOnly then 175 else 143⟩ := by
  simp [cvtComplex, readComplex64, makeComplex_narrow, cvtComponent]

theorem cvtComplex_mixed (readOnly : Bool) (target : Nat) :
    cvtComplex readOnly 15 0x7f800001 0x80000000 16 target =
      some ⟨none, some 0x8000000000000000, target, if readOnly then 176 else 144⟩ ∧
    cvtComplex readOnly 16 0x3ff0000030000000 0xfff8000000000001 8 target =
      some ⟨some 0x3f800002, none, target, if readOnly then 175 else 143⟩ := by
  cases readOnly <;> exact ⟨rfl, rfl⟩

end GoLean.Reflect
