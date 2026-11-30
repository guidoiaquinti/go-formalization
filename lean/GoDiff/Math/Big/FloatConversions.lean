import GoLean.Math.Big.FloatConversions
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatConversions

def main : IO Unit := runTuple fun row => do
  let [kind, sign, sig, offset] := row | throw (IO.userError "expected a Float")
  let magnitude := match kind with
    | 0 => .zero
    | 1 => .finite sig.toNat offset
    | _ => .infinity
  let x : State := ⟨magnitude, sign != 0, 192, 0, 0⟩
  let (u, ua) := uint64 x
  let (i, ia) := int64 x
  let (n, na) := integer x
  let (q, qa) := rational x
  let fraction := (q.map fun (a,b) => s!"{a}/{b}").getD "nil"
  return s!"{u}:{ua}|{i}:{ia}|{(n.map toString).getD "nil"}:{na}|{fraction}:{qa}"
