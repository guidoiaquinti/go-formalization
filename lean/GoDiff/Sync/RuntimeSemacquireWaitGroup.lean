import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RuntimeSemacquireWaitGroup

def main : IO Unit := runTuple fun row => do
  let [count, durable] := row | throw (IO.userError "expected semaphore permit count and durable flag")
  return match GoLean.Sync.runtimeSemacquireWaitGroup count.toNat (durable == 1) with
  | .parked false => "sync.WaitGroup.Wait"
  | .parked true => "sync.WaitGroup.Wait (durable)"
  | .immediate remaining => toString remaining
