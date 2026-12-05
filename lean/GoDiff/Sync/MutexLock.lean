import GoDiff.Math.Bits.Tuple
import GoLean.Sync.MutexLock

def main : IO Unit := runTuple fun row => do
  let [profile] := row | throw (IO.userError "expected mutex profile")
  let lockResult := match GoLean.Sync.mutexLock (if profile == 0 then none else some false) with
    | .acquired => "acquired"
    | .blocked => "blocked"
    | .nilReceiver => "panic"
  let unlockResult := match GoLean.Sync.mutexUnlock (if profile == 0 then none else some (profile == 1)) with
    | .released => "released"
    | .unlockedFatal => "fatal"
    | .nilReceiver => "panic"
  return lockResult ++ " " ++ unlockResult
