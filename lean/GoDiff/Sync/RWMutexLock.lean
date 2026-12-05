import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RWMutexLock

def main : IO Unit := runTuple fun row => do
  let [present, active, early] := row | throw (IO.userError "expected receiver, active and early reader counts")
  let readerCount := if present == 1 then some active else none
  return match GoLean.Sync.rwMutexLock readerCount (-early) with
  | none => "panic"
  | some (count, wait, acquire) => s!"{count} {wait} {acquire}"
