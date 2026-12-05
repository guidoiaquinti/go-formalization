import GoDiff.Math.Bits.Tuple
import GoLean.Sync.NewCond

def main : IO Unit := runTuple fun row => do
  let [identity] := row | throw (IO.userError "expected one locker identity")
  return toString (GoLean.Sync.newCond identity).locker
