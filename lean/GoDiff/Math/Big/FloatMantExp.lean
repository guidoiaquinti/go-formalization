import GoLean.Math.Big.FloatMantExp
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatMantExp

private def render (value : State) : String :=
  let magnitude := match value.magnitude with
    | .zero => "zero"
    | .infinity => "infinity"
    | .finite sig e => s!"finite:{sig}:{e}"
  s!"{magnitude}:{value.negative}:{value.precision}:{value.mode}:{value.accuracy}"

def main : IO Unit := runTuple fun row => do
  let [kind, sign, sig, exponent, p, mode, accuracy, delta] := row |
    throw (IO.userError "expected one Float and an exponent delta")
  let magnitude := match kind with
    | 0 => .zero
    | 1 => .finite sig.toNat (exponent - Int.ofNat (sig.toNat.log2+1))
    | _ => .infinity
  let value : State := ⟨magnitude, sign != 0, p.toNat, mode.toNat, accuracy⟩
  let query := (mantExp value false).1
  let (exp, frac) := mantExp value true
  return s!"{query}/{exp}/{(frac.map render).getD "-"}|{render (setMantExp value delta)}"
