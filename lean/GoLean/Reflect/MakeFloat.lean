import GoLean.Reflect.ValueNumeric

namespace GoLean.Reflect

structure MadeFloat where
  word : Option Nat
  target : Nat
  flags : Nat

private def narrowFloatWord (word : BitVec 64) : Option Nat :=
  if word.toNat % 2^63 > 0x7ff0000000000000 then none
  else (valueSetFloat 13 1 word.toNat).toOption

/-- Go 1.27.0 reflect/value.go:3528–3538. A 4-byte destination
rounds the input to binary32; a wider float destination stores the original
binary64 bits. Narrowed NaNs are represented by classification. -/
def makeFloat (readOnly : Bool) (word : BitVec 64) (size target : Nat) : MadeFloat :=
  let (stored, kind) := if size = 4 then (narrowFloatWord word, 13)
    else (some word.toNat, 14)
  let permission := if readOnly then 32 else 0
  ⟨stored, target, permission ||| 128 ||| kind⟩

theorem makeFloat_wide (readOnly : Bool) (word : BitVec 64) (target : Nat) :
    makeFloat readOnly word 8 target =
      ⟨some word.toNat, target, if readOnly then 174 else 142⟩ := by
  cases readOnly <;> rfl

/-- Binary32 rounding describes the signed result word directly. The
subnormal and normal branches each round their quotient to nearest even. -/
private def binary32Spec (input : Nat) : Nat :=
  let signed := (input / 2^63) * 2^31
  let exponent := (input / 2^52) % 2048
  let significand := 2^52 + input % 2^52
  let rounded (shift : Nat) :=
    let unit := 2^shift
    let quotient := significand / unit
    let twiceRemainder := 2 * (significand % unit)
    if twiceRemainder > unit || twiceRemainder == unit && quotient % 2 == 1 then quotient + 1
    else quotient
  if exponent > 1150 then signed + 255 * 2^23
  else if exponent < 873 then signed
  else if exponent < 897 then signed + rounded (926 - exponent)
  else signed + (exponent - 896) * 2^23 + (rounded 29 - 2^23)

theorem makeFloat_narrow (readOnly : Bool) (word : BitVec 64) (target : Nat)
    (numeric : word.toNat % 2^63 ≤ 0x7ff0000000000000) :
    makeFloat readOnly word 4 target =
      ⟨some (binary32Spec word.toNat), target, if readOnly then 173 else 141⟩ := by
  cases readOnly <;> simp [makeFloat, narrowFloatWord, Nat.not_lt_of_ge numeric] <;> rfl

theorem makeFloat_narrow_nan (readOnly : Bool) (word : BitVec 64) (target : Nat)
    (nan : 0x7ff0000000000000 < word.toNat % 2^63) :
    makeFloat readOnly word 4 target = ⟨none, target, if readOnly then 173 else 141⟩ := by
  cases readOnly <;> simp [makeFloat, narrowFloatWord, nan] <;> rfl

/-- The selected midpoint rounds toward an even significand in either
direction, and the negative minimum half-subnormal preserves its sign. -/
theorem makeFloat_narrow_rounding (readOnly : Bool) (target : Nat) :
    (makeFloat readOnly (BitVec.ofNat 64 0x3ff0000010000000) 4 target).word = some 0x3f800000 ∧
    (makeFloat readOnly (BitVec.ofNat 64 0x3ff0000030000000) 4 target).word = some 0x3f800002 ∧
    (makeFloat readOnly (BitVec.ofNat 64 0xb690000000000000) 4 target).word = some 0x80000000 := by
  cases readOnly <;> exact ⟨rfl, rfl, rfl⟩

end GoLean.Reflect
