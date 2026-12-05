import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RWMutexRLocker

def main : IO Unit := runTuple fun row => do
  let [identity] := row | throw (IO.userError "expected mutex identity")
  let mutex := if identity < 0 then none else some identity
  let adapter := match GoLean.Sync.rwMutexRLocker mutex with
  | .adapter none => "adapter nil"
  | .adapter (some id) => s!"adapter {id}"
  let held := if identity < 0 then none else some identity.toNat
  let lockResult := match GoLean.Sync.rlockerLock (GoLean.Sync.rwMutexRLocker held) with
    | .error _ => "panic"
    | .ok readers => toString readers
  let unlockResult := match GoLean.Sync.rlockerUnlock (GoLean.Sync.rwMutexRLocker (held.map (· + 1))) with
    | .error .nilReceiver => "panic"
    | .error .noReadHold => "invalid"
    | .ok readers => toString readers
  return adapter ++ " | " ++ lockResult ++ " | " ++ unlockResult
