import GoLean.Reflect.MakeFloat
import GoLean.Reflect.MakeFloat32
import GoLean.Reflect.ValueAccessors

namespace GoLean.Reflect

/-- Go 1.27.0 reflect/value.go:3619–3627. Float32 to float32 bypasses
widening. Other pairs read with Value.Float before construction, with
widened source NaNs represented by classification. -/
def cvtFloat (readOnly : Bool) (sourceKind input size target : Nat) : Option MadeFloat := do
  if sourceKind = 13 ∧ size = 4 then
    let result := makeFloat32 readOnly (BitVec.ofNat 32 input) target
    return ⟨some result.word.toNat, result.target, result.flags⟩
  else
    let wide ← valueFloat sourceKind input
    let result := makeFloat readOnly (BitVec.ofNat 64 wide) size target
    return if sourceKind = 13 ∧ input % 2^31 > 0x7f800000 then { result with word := none }
      else result

private def widenedFloat32 (input : Nat) : Nat :=
  let word := input % 2^32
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

private theorem readFloat32 (input : Nat) : valueFloat 13 input = some (widenedFloat32 input) := rfl

theorem cvtFloat_same32 (readOnly : Bool) (input target : Nat) :
    cvtFloat readOnly 13 input 4 target =
      some ⟨some (input % 2^32), target, if readOnly then 173 else 141⟩ := by
  simp [cvtFloat, makeFloat32_result]

theorem cvtFloat_widen (readOnly : Bool) (input target : Nat) :
    cvtFloat readOnly 13 input 8 target =
      some ⟨(if input % 2^31 > 0x7f800000 then none else
        some (widenedFloat32 input % 2^64)), target, if readOnly then 174 else 142⟩ := by
  by_cases nan : input % 2^31 > 0x7f800000 <;>
    simp [cvtFloat, readFloat32, makeFloat_wide, nan]

theorem cvtFloat_from64 (readOnly : Bool) (input size target : Nat) :
    cvtFloat readOnly 14 input size target = some (makeFloat readOnly (BitVec.ofNat 64 input) size target) := by
  simp [cvtFloat, valueFloat]
  congr 1
  apply BitVec.eq_of_toNat_eq
  simp

end GoLean.Reflect
