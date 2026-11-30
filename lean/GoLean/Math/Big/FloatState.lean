namespace GoLean.Math.Big.FloatState

/-- The observed Float state, following Go 1.27.0 math/big/float.go:202–206,
    642–694 and 1182–1194. A finite magnitude is significand times 2 to the exponent. -/
inductive Magnitude where
  | zero
  | finite (significand : Nat) (exponent : Int)
  | infinity

structure State where
  magnitude : Magnitude
  negative : Bool
  precision : Nat
  mode : Nat
  accuracy : Int

def setMode (z : State) (mode : Nat) : State :=
  { z with mode, accuracy := 0 }

def setInf (z : State) (negative : Bool) : State :=
  { z with magnitude := .infinity, negative, accuracy := 0 }

def copy (z x : State) (same : Bool) : State :=
  if same then z else x

private def roundUp (mode : Nat) (negative : Bool) (q residual factor : Nat) : Bool :=
  if residual = 0 then false else
  match mode with
  | 0 => 2 * residual > factor || (2 * residual == factor && q % 2 == 1)
  | 1 => 2 * residual ≥ factor
  | 2 => false
  | 3 => true
  | 4 => negative
  | _ => !negative

private def rounded (z : State) : State :=
  match z.magnitude with
  | .finite sig exp =>
    let dropped := sig.log2 + 1 - z.precision
    if dropped == 0 then z else
      let factor := 2 ^ dropped
      let q := sig / factor
      let residual := sig % factor
      let up := roundUp z.mode z.negative q residual factor
      let accuracy := if residual == 0 then 0 else if up != z.negative then 1 else -1
      { z with magnitude := .finite (q + (if up then 1 else 0)) (exp + Int.ofNat dropped), accuracy }
  | _ => z

def set (z x : State) (same : Bool) : State :=
  if same then { z with accuracy := 0 }
  else
    let result := { z with magnitude := x.magnitude, negative := x.negative, accuracy := 0 }
    if z.precision == 0 then { result with precision := x.precision }
    else if z.precision < x.precision then rounded result
    else result

def abs (z x : State) (same : Bool) : State :=
  { set z x same with negative := false }

def neg (z x : State) (same : Bool) : State :=
  let result := set z x same
  { result with negative := !result.negative }

theorem copy_alias (z x : State) : copy z x true = z := rfl
theorem setMode_exact (z : State) (m : Nat) : (setMode z m).accuracy = 0 := rfl
theorem setInf_sign (z : State) (b : Bool) : (setInf z b).negative = b := rfl
theorem set_alias_exact (z x : State) : (set z x true).accuracy = 0 := rfl
theorem abs_nonnegative (z x : State) (same : Bool) : (abs z x same).negative = false := rfl
theorem neg_sign (z x : State) (same : Bool) :
    (neg z x same).negative = !(set z x same).negative := rfl

end GoLean.Math.Big.FloatState
