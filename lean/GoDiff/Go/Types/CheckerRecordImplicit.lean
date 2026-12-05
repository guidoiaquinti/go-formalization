import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerRecordImplicit

open GoLean.Go.Types.CheckerRecordImplicit

private def identity (code : Int) : Option Nat :=
  if code < 0 then none else some code.toNat

def main : IO Unit := runTuple fun row => do
  let enabled :: ni :: oi :: mask :: [] := row | throw (IO.userError "expected recording profile")
  let before : State := if enabled == 0 then none else some fun key =>
    if mask.toNat.testBit key then some (key % 4) else none
  let (panicked, after) := record before (identity ni) (identity oi)
  let status := if panicked then "panic:" else "ok:"
  return status ++ match after with
    | none => "disabled"
    | some m => String.intercalate "," ([0, 1, 2, 3].map fun k =>
      (m k).elim "-" toString)
