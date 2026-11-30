import GoLean.Math.Big.ProbablyPrime
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big

def main : IO Unit := runTuple fun row => do
  let [width, publicCall, n, reps, forceTwo] := row
    | throw (IO.userError "expected word width, operation, operand, repetitions and force-two flag")
  if publicCall != 0 then
    match ProbablyPrime.probablyPrime width.toNat n reps with
    | .probable => return "true"
    | .composite => return "false"
    | .negativeRepetitions => return "negative repetitions"
    | .unexpected message => throw (IO.userError message)
  else
    match MillerRabin.probablyPrimeMillerRabin width.toNat n.toNat reps (forceTwo != 0) with
    | .probable => return "true"
    | .composite => return "false"
    | .underflow => return "underflow"
    | .emptyLimit => return "empty limit"
    | .sampleLimit => throw (IO.userError "random rejection limit exhausted")
