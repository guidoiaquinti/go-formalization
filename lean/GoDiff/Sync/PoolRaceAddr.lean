import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolRaceAddr

def main : IO Unit := runTuple fun row => do
  let [ptr] := row | throw (IO.userError "expected one data word")
  return toString (GoLean.Sync.poolRaceAddrSlot ptr.toNat)
