import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RuntimeSemacquire

def main : IO Unit := runTuple fun row => do
  let [count] := row | throw (IO.userError "expected semaphore permit count")
  return match GoLean.Sync.runtimeSemacquire count.toNat with
  | none => "wait"
  | some remaining => toString remaining
