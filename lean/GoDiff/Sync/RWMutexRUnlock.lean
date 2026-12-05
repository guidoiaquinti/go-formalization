import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RWMutexRUnlock

def main : IO Unit := runTuple fun row => do
  let [present, count] := row | throw (IO.userError "expected receiver presence and reader count")
  let readerCount := if present == 1 then some count else none
  return match GoLean.Sync.rwMutexRUnlock readerCount with
  | none => "panic"
  | some (next, slow) => s!"{next} {slow}"
