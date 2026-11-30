import GoLean.Go.Constant.Integer

namespace GoLean.Go.Constant

inductive FloatClass where
  | zero
  | finite (exponent : Int)
  | infinity

def smallFloatExponent (exponent : Int) : Bool :=
  -4096 < exponent && exponent < 4096

def smallFloatValue : FloatClass → Bool
  | .zero => true
  | .finite e => smallFloatExponent e
  | .infinity => false

/-- Binary64 Frexp exponent from the normal exponent field or the highest subnormal bit. -/
def smallFloat64Value (bits : BitVec 64) : Bool :=
  let field := (bits.toNat / 2^52) % 2048
  let mantissa := bits.toNat % 2^52
  if field == 2047 then mantissa != 0
  else
    let exponent : Int := if field != 0 then Int.ofNat field - 1022
      else if mantissa == 0 then 0 else Int.ofNat mantissa.log2 - 1073
    smallFloatExponent exponent

inductive FloatResult where
  | sharedZero
  | preserved
  | unknown

def makeFloatValue : FloatClass → FloatResult
  | .zero => .sharedZero
  | .finite _ => .preserved
  | .infinity => .unknown

structure FractionTerms where
  n : Int
  d : Nat

def ratExactDisplay (frac : FractionTerms) : String :=
  if frac.d == 1 then toString frac.n else toString frac.n ++ "/" ++ toString frac.d

inductive FractionOperand where
  | integer (x : IntegerValue)
  | rat (value : FractionTerms)
  | float (kind : FloatClass) (exact : FractionTerms)
  | unknown
  | other

def constantNum : FractionOperand → Option IntegerValue
  | .integer x => some x
  | .rat terms => some (makeInt terms.n)
  | .float kind terms => some (if smallFloatValue kind then makeInt terms.n else .unknown)
  | .unknown => some .unknown
  | .other => none

def constantDenom : FractionOperand → Option IntegerValue
  | .integer _ => some (.small 1)
  | .rat terms => some (makeInt (Int.ofNat terms.d))
  | .float kind terms => some (if smallFloatValue kind then makeInt (Int.ofNat terms.d) else .unknown)
  | .unknown => some .unknown
  | .other => none

theorem smallFloatValue_boundaries :
    smallFloatValue (.finite 4095) = true ∧ smallFloatValue (.finite 4096) = false := by decide
theorem smallFloat64Value_infinite : smallFloat64Value 0x7ff0000000000000 = false := rfl
theorem makeFloatValue_zero : makeFloatValue .zero = .sharedZero := rfl
theorem ratExactDisplay_integral (n : Int) : ratExactDisplay ⟨n, 1⟩ = toString n := rfl
theorem constantNum_integer (x : IntegerValue) : constantNum (.integer x) = some x := rfl
theorem constantDenom_integer (x : IntegerValue) : constantDenom (.integer x) = some (.small 1) := rfl

end GoLean.Go.Constant
