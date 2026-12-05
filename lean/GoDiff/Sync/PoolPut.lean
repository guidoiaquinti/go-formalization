import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolPut

def main : IO Unit := runTuple fun row => do
  let value :: privateSlot :: shared := row | throw (IO.userError "expected value and local state")
  let slot (n : Int) := if n = 0 then none else some n
  let (privateAfter, sharedAfter) := GoLean.Sync.poolPut (slot value) (slot privateSlot) shared
  return String.intercalate " " ((privateAfter.getD 0 :: sharedAfter).map toString)
