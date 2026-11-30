namespace GoLean.Math.Big.FloatObservers

inductive FloatForm where
  | zero | finite | infinite
  deriving BEq

structure FloatView where
  form : FloatForm
  negative : Bool
  precision : Nat
  exponent : Int
  mantissa : Nat
  storedBits : Nat
  mode : Nat
  accuracy : Int

def floatPrec (x : FloatView) : Nat := x.precision
def floatMode (x : FloatView) : Nat := x.mode
def floatAcc (x : FloatView) : Int := x.accuracy
def floatSignbit (x : FloatView) : Bool := x.negative
def floatIsInf (x : FloatView) : Bool := x.form == .infinite
def floatSign (x : FloatView) : Int :=
  if x.form == .zero then 0 else if x.negative then -1 else 1

def floatMinPrec (x : FloatView) : Nat :=
  if x.form != .finite then 0
  else
    let lowest := x.mantissa &&& (2^x.storedBits - x.mantissa)
    x.storedBits - lowest.log2

def floatIsInt (x : FloatView) : Bool :=
  match x.form with
  | .zero => true
  | .infinite => false
  | .finite => 0 < x.exponent &&
      (x.precision ≤ x.exponent.toNat || floatMinPrec x ≤ x.exponent.toNat)

def accuracyString : Int → String
  | -1 => "Below"
  | 0 => "Exact"
  | 1 => "Above"
  | i => s!"Accuracy({i})"

def roundingModeString : Nat → String
  | 0 => "ToNearestEven"
  | 1 => "ToNearestAway"
  | 2 => "ToZero"
  | 3 => "AwayFromZero"
  | 4 => "ToNegativeInf"
  | 5 => "ToPositiveInf"
  | i => s!"RoundingMode({i})"

private def negativeZero : FloatView := ⟨.zero,true,0,0,0,0,0,0⟩
private def negativeInfinity : FloatView := ⟨.infinite,true,0,0,0,0,0,0⟩
private def half : FloatView := ⟨.finite,false,65,0,2^63,64,0,0⟩

theorem floatPrec_stored (x : FloatView) : floatPrec x = x.precision := rfl
theorem floatMode_stored (x : FloatView) : floatMode x = x.mode := rfl
theorem floatAcc_stored (x : FloatView) : floatAcc x = x.accuracy := rfl
theorem floatSignbit_zero : floatSignbit negativeZero = true := rfl
theorem floatIsInf_negative : floatIsInf negativeInfinity = true := rfl
theorem floatSign_zero : floatSign negativeZero = 0 := rfl
theorem floatMinPrec_half : floatMinPrec half = 1 := rfl
theorem floatIsInt_half : floatIsInt half = false := rfl
theorem accuracyString_signed : accuracyString (-128) = "Accuracy(-128)" := rfl
theorem roundingModeString_unknown : roundingModeString 255 = "RoundingMode(255)" := rfl

end GoLean.Math.Big.FloatObservers
