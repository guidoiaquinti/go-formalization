import GoDiff.Math.Bits.Tuple
import GoLean.Sync.HasWaitingReaders

def main : IO Unit := runTuple fun row => do
  let [count] := row | throw (IO.userError "expected reader count")
  return toString (GoLean.Sync.hasWaitingReaders count)
