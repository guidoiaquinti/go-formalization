import GoLean.Math.Big.VectorShift
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.VectorShift

def main : IO Unit := runTuple fun row => do
  let [w,n,x,s] := row | throw (IO.userError "expected word width, count, input and shift")
  let wire := fun (r : Nat × Nat) => s!"{r.1}:{r.2}"
  return wire (lshVU w.toNat n.toNat x.toNat s.toNat) ++ "|" ++
    wire (rshVU w.toNat n.toNat x.toNat s.toNat)
