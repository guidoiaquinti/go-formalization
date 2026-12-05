import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.TypeParamsByIdLess

open GoLean.Go.Types.TypeParamsByIdLess

private def projectedID (raw : Int) : Option Nat :=
  if raw < 0 then none else some raw.toNat

def main : IO Unit := runTuple fun row => do
  let [x, y] := row | throw (IO.userError "expected two projected parameter IDs")
  return (less (projectedID x) (projectedID y)).elim "panic" toString
