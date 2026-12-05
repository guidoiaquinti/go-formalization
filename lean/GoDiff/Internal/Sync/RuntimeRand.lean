import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.RuntimeRand

def main : IO Unit := runTuple fun row => do
  let [word] := row | throw (IO.userError "expected a uint64 runtime draw")
  return toString (GoLean.Internal.Sync.runtimeRand (BitVec.ofNat 64 word.toNat)).toNat
