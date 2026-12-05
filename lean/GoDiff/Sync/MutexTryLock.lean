import GoDiff.Math.Bits.Tuple
import GoLean.Sync.MutexTryLock

def main : IO Unit := runTuple fun row => do
  let mut held := false
  let mut results := []
  for action in row do
    if action == 0 then
      held := false
    else
      let (acquired, next) := GoLean.Sync.mutexTryLock held
      held := next
      results := toString acquired :: results
  return String.intercalate " " ("results" :: results.reverse)
