import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RWMutexRUnlockSlow

def main : IO Unit := runTuple fun row => do
  let [r, waiters] := row | throw (IO.userError "expected reader count and waiter count")
  return match GoLean.Sync.rwMutexRUnlockSlow r waiters with
  | .fatalUnlocked => "fatal"
  | .updated next released => s!"{next} {released}"
