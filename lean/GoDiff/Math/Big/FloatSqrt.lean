import GoLean.Math.Big.FloatSqrt
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatSqrt

def main : IO Unit := runTuple fun row => do
  let [op, form, neg, sig, exp, xPrec, xMode, zPrec, zMode, alias] := row
    | throw (IO.userError "expected square root fixture")
  let magnitude := if form == 0 then .zero else if form == 1 then .finite sig.toNat exp else .infinity
  let x : State := ⟨magnitude, neg != 0, xPrec.toNat, xMode.toNat, 0⟩
  let z : State := if alias != 0 then x else ⟨.zero, false, zPrec.toNat, zMode.toNat, 0⟩
  let value ← if op == 0 then
      let result := sqrt z x
      match result.failure with
      | some message => pure (Except.error message)
      | none => pure (Except.ok result.state)
    else match sqrtInverse z x with
      | some value => pure (Except.ok value)
      | none => throw (IO.userError "unexpected inverse square root seed")
  match value with
  | .error m => return m
  | .ok z =>
    let mag := match z.magnitude with
      | .zero => "0"
      | .infinity => "inf"
      | .finite n e =>
        let a := n * 2^e.toNat
        let b := 2^(-e).toNat
        let g := Nat.gcd a b
        s!"{a/g}/{b/g}"
    return s!"{mag}:{z.negative}:{z.precision}:{z.mode}"
