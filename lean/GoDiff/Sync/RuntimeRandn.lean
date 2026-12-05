import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RuntimeRandn

def main : IO Unit := runTuple fun row => do
  let [word, bound] := row | throw (IO.userError "expected a random word and bound")
  return toString (GoLean.Sync.runtimeRandn word.toNat bound.toNat)
