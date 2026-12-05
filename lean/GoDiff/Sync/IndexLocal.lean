import GoDiff.Math.Bits.Tuple
import GoLean.Sync.IndexLocal

def main : IO Unit := runTuple fun row => do
  let [width, base, index, stride] := row | throw (IO.userError "expected width, base, index and stride")
  return toString (GoLean.Sync.indexLocal width.toNat base.toNat index.toNat stride.toNat)
