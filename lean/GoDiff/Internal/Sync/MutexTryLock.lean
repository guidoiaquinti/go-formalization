import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.MutexTryLock

def main : IO Unit := runTuple fun row => do
  let [initial] := row | throw (IO.userError "expected mutex state")
  let state ← wordInput 32 initial
  let (acquired, next) := GoLean.Internal.Sync.mutexTryLock state state
  return s!"{acquired} {next.toNat}"
