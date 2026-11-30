import GoLean.Math.Big.RatInternals
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.RatInternals

def main : IO Unit := runTuple fun row => do
  let [a,an,b,bn] := row | throw (IO.userError "expected rational numerator and denominator")
  let x : SignedMagnitude := ⟨a.toNat, an != 0⟩
  let y : SignedMagnitude := ⟨b.toNat, bn != 0⟩
  let z := ratNorm ⟨x,y⟩
  let wire := fun (value : SignedMagnitude) => s!"{value.magnitude}:{if value.negative then 1 else 0}"
  return s!"{wire z.numerator}:{wire z.denominator}|{mulDenom x.magnitude y.magnitude}|{wire (scaleDenom x y.magnitude)}"
