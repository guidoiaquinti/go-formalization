import GoLean.Math.Big.NatBitObservers
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.NatBitObservers

def main : IO Unit := runTuple fun row => do
  let [w,i,n,a,b,c,d] := row | throw (IO.userError "expected native words and queried bit index")
  let width := w.toNat
  let words := ([a,b,c,d].map Int.toNat).take n.toNat
  let (exp,power) := isPow2 width words
  let code := fun b : Bool => if b then 1 else 0
  return s!"{nlz width a.toNat}:{bitLen width words}:{trailingZeroBits width words}:{exp}:{code power}:{bit width words i.toNat}:{code (sticky width words i.toNat)}"
