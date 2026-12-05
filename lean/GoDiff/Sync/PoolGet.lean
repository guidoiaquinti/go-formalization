import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolGet

def main : IO Unit := runTuple fun row => do
  let privateSlot :: slow :: newValue :: shared := row
    | throw (IO.userError "expected private, slow, New and shared values")
  let slot (n : Int) := if n = 0 then none else some n
  let callback := if newValue < 0 then none else some (slot newValue)
  let (value, rest, called) :=
    GoLean.Sync.poolGet (slot privateSlot) shared (slot slow) callback
  return String.intercalate " " ((value.getD 0 :: (if called then 1 else 0) :: rest).map toString)
