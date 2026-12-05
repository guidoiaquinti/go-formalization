import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.IfacePairIdentical

open GoLean.Go.Types.IfacePairIdentical

private def profile (x y prev : Int) : Option Pair :=
  if x < 0 then none
  else some ⟨x.toNat, y.toNat, if prev < 0 then none else some prev.toNat⟩

def main : IO Unit := runTuple fun row => do
  let [x, y, prev, u, v, otherPrev] := row |
    throw (IO.userError "incomplete interface pair")
  return match identical (profile x y prev) (profile u v otherPrev) with
  | .error () => "panic"
  | .ok value => toString value
