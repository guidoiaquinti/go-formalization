import GoLean.Math.Big.FloatIEEE
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatIEEE

def main : IO Unit := runTuple fun row => do
  let [kind, sign, sig, offset, mode] := row | throw (IO.userError "expected a Float")
  let magnitude := match kind with
    | 0 => .zero
    | 1 => .finite sig.toNat offset
    | _ => .infinity
  let x : State := ⟨magnitude, sign != 0, 192, mode.toNat, 0⟩
  let (s, sa) := float32 x
  let (d, da) := float64 x
  return s!"{s}:{sa}|{d}:{da}"
