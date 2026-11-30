import GoLean.Math.Big.VectorArith
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.VectorArith

def main : IO Unit := runTuple fun row => do
  let [width,n,x,y,scalar] := row | throw (IO.userError "expected vector operands")
  let w := width.toNat
  let k := n.toNat
  let a := x.toNat
  let b := y.toNat
  let wire := fun (r : Nat × Nat) => s!"{r.1}:{r.2}"
  return String.intercalate "|" [wire (addVV w k a b), wire (subVV w k a b),
    wire (addVW w k a scalar.toNat), wire (subVW w k a scalar.toNat)]
