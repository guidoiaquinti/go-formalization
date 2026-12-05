import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.RuntimeSemacquireMutex

private def render : GoLean.Sync.MutexAcquireResult → String
  | .parked lifo reason => s!"{reason} {lifo}"
  | .immediate remaining => toString remaining

def main : IO Unit := runTuple fun row => do
  let [count, flag] := row | throw (IO.userError "expected semaphore permit count and LIFO flag")
  let lifo := flag == 1
  let reader := GoLean.Sync.runtimeSemacquireRWMutexR count.toNat lifo
  let writer := GoLean.Sync.runtimeSemacquireRWMutex count.toNat lifo
  let mutex := GoLean.Internal.Sync.runtimeSemacquireMutex count.toNat lifo
  return s!"{render reader} | {render writer} | {render mutex}"
