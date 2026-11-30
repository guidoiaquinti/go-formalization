import GoLean.Go.Constant.ToFloat

namespace GoLean.Go.Constant

structure IntConversion where
  value : IntegerValue
  retained : Bool

private def unknownInt : IntConversion := ⟨.unknown, false⟩

private def convertedInt (n : Int) (retained : Bool) : IntConversion :=
  let value := makeInt n
  ⟨value, match value with | .large _ => retained | _ => false⟩

/-- Frexp-style exponent, computed from a positive exact numerator and denominator. -/
private def fractionExponent (a b : Nat) : Int :=
  let guess := Int.ofNat a.log2 - Int.ofNat b.log2
  let lower := a * 2 ^ (-guess).toNat < b * 2 ^ guess.toNat
  if lower then guess else guess + 1

/-- Round a magnitude on the grid of 508 significant binary bits. The
    away-from-zero pass selects the next grid point if the quotient is inexact. -/
private def integralRounded (a b : Nat) (exponent : Int) (away : Bool) : Option Nat :=
  let shift := exponent - 508
  let unitNum := 2 ^ shift.toNat
  let unitDen := 2 ^ (-shift).toNat
  let dividend := a * unitDen
  let divisor := b * unitNum
  let q := dividend / divisor
  let rounded := if away && dividend % divisor != 0 then q + 1 else q
  let numerator := rounded * unitNum
  if numerator % unitDen == 0 then some (numerator / unitDen) else none

private def fromFloat (value : FloatPayload) : IntConversion :=
  match value with
  | .infinity _ => unknownInt
  | .finite terms _ =>
    if terms.n = 0 then convertedInt 0 false
    else
      let m := terms.n.natAbs
      let e := fractionExponent m terms.d
      if !smallFloatExponent e then unknownInt
      else
        let candidate :=
          if m % terms.d == 0 then some (m / terms.d)
          else (integralRounded m terms.d e false).orElse (fun _ => integralRounded m terms.d e true)
        match candidate with
        | none => unknownInt
        | some n => convertedInt (if terms.n < 0 then -(Int.ofNat n) else Int.ofNat n) false

private def fromRational (terms : FractionTerms) (retained : Bool) : IntConversion :=
  if terms.d = 1 then convertedInt terms.n retained else unknownInt

/-- Go 1.27.0 src/go/constant/value.go:876–927. Fraction terms are the exact
    value of the initialized carrier, and rational inputs are canonical. -/
def toIntConstant : FloatOperand → Except String IntConversion
  | .small word => .ok ⟨.small word, false⟩
  | .wide n => .ok ⟨.large n, true⟩
  | .rational terms => .ok (fromRational terms true)
  | .floating value _ => .ok (fromFloat value)
  | operand@(.complex ..) => do
    match ← toFloatConstant operand with
    | .unknown => return unknownInt
    | .rational terms retained => return fromRational terms retained
    | .floating value _ _ => return fromFloat value
  | .unknown | .other _ => .ok unknownInt

theorem toIntConstant_small (word : BitVec 64) :
    toIntConstant (.small word) = .ok ⟨.small word, false⟩ := rfl

theorem toIntConstant_wide (n : Int) :
    toIntConstant (.wide n) = .ok ⟨.large n, true⟩ := rfl

theorem toIntConstant_nonintegerRat (terms : FractionTerms) (nonintegral : terms.d ≠ 1) :
    toIntConstant (.rational terms) = .ok ⟨.unknown, false⟩ := by
  simp [toIntConstant, fromRational, unknownInt, nonintegral]

theorem toIntConstant_infinity (negative : Bool) (prec : Nat) :
    toIntConstant (.floating (.infinity negative) prec) = .ok ⟨.unknown, false⟩ := rfl

theorem toIntConstant_complexUnknown (re : FloatOperand) :
    toIntConstant (.complex re .unknown) = .ok ⟨.unknown, false⟩ := rfl

set_option exponentiation.threshold 1024 in
set_option maxRecDepth 4096 in
theorem toIntConstant_roundsTowardZero :
    toIntConstant (.floating (.finite ⟨Int.ofNat (2^509+1), 2^509⟩ false) 512) =
      .ok ⟨.small 1, false⟩ := rfl

set_option exponentiation.threshold 1024 in
set_option maxRecDepth 4096 in
theorem toIntConstant_roundsAwayFromZero :
    toIntConstant (.floating (.finite ⟨Int.ofNat (2^509-1), 2^509⟩ false) 512) =
      .ok ⟨.small 1, false⟩ := rfl

set_option exponentiation.threshold 1024 in
set_option maxRecDepth 4096 in
theorem toIntConstant_exactFractionRemainsNonintegral :
    toIntConstant (.floating (.finite ⟨Int.ofNat (2^508-1), 2^508⟩ false) 512) =
      .ok ⟨.unknown, false⟩ := rfl

set_option exponentiation.threshold 1024 in
set_option maxRecDepth 4096 in
theorem toIntConstant_prefersTowardZero :
    toIntConstant (.floating (.finite ⟨Int.ofNat (2^509+1), 2⟩ false) 512) =
      .ok ⟨.large (Int.ofNat (2^508)), false⟩ := rfl

end GoLean.Go.Constant
