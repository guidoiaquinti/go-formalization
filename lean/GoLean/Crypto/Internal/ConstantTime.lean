import Init.Data.BitVec.Lemmas

namespace GoLean.Crypto.Internal.ConstantTime

inductive Profile where
  | intrinsic
  | source

/-- Go 1.27.0 crypto/internal/constanttime/constant_time.go:38–42.
The compiler intrinsic returns the normalized bit. The source body panics. -/
def boolToUint8 : Profile → Bool → Option Nat
  | .intrinsic, value => some (if value then 1 else 0)
  | .source, _ => none

/-- Go 1.27.0 crypto/internal/constanttime/constant_time.go:13–21. -/
def select (profile : Profile) (v x y : BitVec width) : Option (BitVec width) := do
  let bit ← boolToUint8 profile (v != 0)
  let minus := BitVec.ofNat width bit - 1
  return (~~~minus &&& x) ||| (minus &&& y)

/-- Go 1.27.0 crypto/internal/constanttime/constant_time.go:23–25. -/
def byteEq (profile : Profile) (x y : BitVec 8) : Option Nat :=
  boolToUint8 profile (x == y)

/-- Go 1.27.0 crypto/internal/constanttime/constant_time.go:28–30. -/
def eq (profile : Profile) (x y : BitVec 32) : Option Nat :=
  boolToUint8 profile (x == y)

/-- Go 1.27.0 crypto/internal/constanttime/constant_time.go:34–36. -/
def lessOrEq (profile : Profile) (x y : BitVec width) : Option Nat :=
  boolToUint8 profile (x.toInt ≤ y.toInt)

theorem boolToUint8_one (value : Bool) :
    boolToUint8 .intrinsic value = some 1 ↔ value = true := by
  cases value <;> decide

theorem boolToUint8_source (value : Bool) : boolToUint8 .source value = none := rfl

theorem byteEq_one (x y : BitVec 8) : byteEq .intrinsic x y = some 1 ↔ x = y := by
  by_cases same : x = y <;> simp [byteEq, boolToUint8, beq_iff_eq, same]

theorem eq_one (x y : BitVec 32) : eq .intrinsic x y = some 1 ↔ x = y := by
  by_cases same : x = y <;> simp [eq, boolToUint8, beq_iff_eq, same]

theorem lessOrEq_one (x y : BitVec width) :
    lessOrEq .intrinsic x y = some 1 ↔ x.toInt ≤ y.toInt := by
  by_cases ordered : x.toInt ≤ y.toInt <;> simp [lessOrEq, boolToUint8, ordered]

theorem select_zero (x y : BitVec width) : select .intrinsic 0 x y = some y := by
  simp [select, boolToUint8, BitVec.neg_one_eq_allOnes]

theorem select_one (x y : BitVec width) (positive : 0 < width) :
    select .intrinsic 1 x y = some x := by
  simp [select, boolToUint8, bne_iff_ne, Nat.ne_of_gt positive]

end GoLean.Crypto.Internal.ConstantTime

namespace GoLean.Crypto.Subtle

-- Go 1.27.0 crypto/subtle/constant_time.go:27–52 forwards to the internal package.
def constantTimeSelect := @GoLean.Crypto.Internal.ConstantTime.select
def constantTimeByteEq := GoLean.Crypto.Internal.ConstantTime.byteEq
def constantTimeEq := GoLean.Crypto.Internal.ConstantTime.eq
def constantTimeLessOrEq := @GoLean.Crypto.Internal.ConstantTime.lessOrEq

theorem constantTimeByteEq_one (x y : BitVec 8) :
    constantTimeByteEq .intrinsic x y = some 1 ↔ x = y :=
  GoLean.Crypto.Internal.ConstantTime.byteEq_one x y

theorem constantTimeEq_one (x y : BitVec 32) :
    constantTimeEq .intrinsic x y = some 1 ↔ x = y :=
  GoLean.Crypto.Internal.ConstantTime.eq_one x y

theorem constantTimeLessOrEq_one (x y : BitVec width) :
    constantTimeLessOrEq .intrinsic x y = some 1 ↔ x.toInt ≤ y.toInt :=
  GoLean.Crypto.Internal.ConstantTime.lessOrEq_one x y

theorem constantTimeSelect_zero (x y : BitVec width) :
    constantTimeSelect .intrinsic 0 x y = some y :=
  GoLean.Crypto.Internal.ConstantTime.select_zero x y

theorem constantTimeSelect_one (x y : BitVec width) (positive : 0 < width) :
    constantTimeSelect .intrinsic 1 x y = some x :=
  GoLean.Crypto.Internal.ConstantTime.select_one x y positive

end GoLean.Crypto.Subtle
