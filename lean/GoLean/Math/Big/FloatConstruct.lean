import GoLean.Math.Big.FloatState

namespace GoLean.Math.Big.FloatConstruct

open GoLean.Math.Big.FloatState (State Magnitude set)

private def effectiveBits (n : Nat) : Nat :=
  if n = 0 then 0 else n.log2 + 1

private def withDefault (z : State) (precision : Nat) : State :=
  if z.precision = 0 then { z with precision } else z

private def construct (z : State) (defaultPrec : Nat) (negative : Bool) (magnitude : Magnitude) :
    State :=
  let target := withDefault z defaultPrec
  match magnitude with
  | .finite n _ =>
    set target ⟨magnitude, negative, max defaultPrec (effectiveBits n), target.mode, 0⟩ false
  | _ => { target with magnitude, negative, accuracy := 0 }

private def integralMagnitude (n : Nat) : Magnitude :=
  if n == 0 then .zero else .finite n 0

/-- Go 1.27.0 math/big/float.go:509–548 and 601–622. -/
def setBits64 (z : State) (negative : Bool) (word : BitVec 64) : State :=
  construct z 64 negative (integralMagnitude word.toNat)

def setUint64 (z : State) (word : BitVec 64) : State :=
  setBits64 z false word

def setInt64 (z : State) (word : BitVec 64) : State :=
  setBits64 z (word.toInt < 0) (BitVec.ofNat 64 word.toInt.natAbs)

def setInt (z : State) (value : Int) : State :=
  construct z (max 64 (effectiveBits value.natAbs)) (value < 0) (integralMagnitude value.natAbs)

/-- Go 1.27.0 math/big/float.go:166–190. -/
def setPrec (z : State) (precision : Nat) : State :=
  if precision == 0 then
    match z.magnitude with
    | .finite _ _ =>
      { z with precision := 0, magnitude := .zero, accuracy := if z.negative then 1 else -1 }
    | _ => { z with precision := 0, accuracy := 0 }
  else
    let target := { z with precision := min precision 4294967295 }
    set target z false

/-- On NaN, Go changes default precision before raising ErrNaN. -/
def setFloat64 (z : State) (word : BitVec 64) : Option String × State :=
  let n := word.toNat
  let negative := n.testBit 63
  let field := n / 2^52 % 2048
  let fraction := n % 2^52
  if field == 2047 then
    if fraction == 0 then (none, construct z 53 negative .infinity)
    else (some "Float.SetFloat64(NaN)", withDefault z 53)
  else
    let magnitude :=
      if field == 0 then
        if fraction == 0 then .zero else .finite fraction (-1074)
      else .finite (2^52+fraction) (Int.ofNat field-1075)
    (none, construct z 53 negative magnitude)

def newFloat (word : BitVec 64) : Except String State :=
  match setFloat64 ⟨.zero, false, 0, 0, 0⟩ word with
  | (none, state) => .ok state
  | (some _, _) => .error "NewFloat(NaN)"

def nanError (message : List Nat) : List Nat := message

theorem setBits64_sign (z : State) : (setBits64 z true 0).negative = true := by
  by_cases h : z.precision = 0 <;> simp [setBits64, construct, integralMagnitude, withDefault, h]

theorem setUint64_matches (z : State) (word : BitVec 64) :
    setUint64 z word = setBits64 z false word := rfl

theorem setInt64_min (z : State) :
    setInt64 z 0x8000000000000000 = setBits64 z true 0x8000000000000000 := rfl

theorem setInt_zero_mode (z : State) : (setInt z 0).mode = z.mode := by
  by_cases h : z.precision = 0 <;> simp [setInt, effectiveBits, integralMagnitude, construct, withDefault, h]

theorem setPrec_zero (z : State) : (setPrec z 0).precision = 0 := by
  cases h : z.magnitude <;> simp [setPrec, h]

theorem setFloat64_nan (z : State) :
    (setFloat64 z 0x7ff8000000000000).1 = some "Float.SetFloat64(NaN)" := rfl

theorem newFloat_nan : newFloat 0x7ff8000000000000 = .error "NewFloat(NaN)" := rfl

theorem nanError_bytes (s : List Nat) : nanError s = s := rfl

end GoLean.Math.Big.FloatConstruct
