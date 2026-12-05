import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Fnv.Sum64

open GoLean.Hash.Fnv.Sum64

def main : IO Unit := runTuple fun row => do
  let [word] := row | throw (IO.userError "expected one accumulator word")
  let state ← wordInput 64 word
  return s!"{(sum64 state).toNat} {(sum64a state).toNat}"
