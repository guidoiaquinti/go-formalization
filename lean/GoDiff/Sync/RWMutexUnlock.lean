import GoDiff.Math.Bits.Tuple
import GoLean.Sync.RWMutexUnlock

def main : IO Unit := runTuple fun row => do
  let [present, count] := row | throw (IO.userError "expected receiver presence and reader count")
  let readerCount := if present == 1 then some count else none
  return match GoLean.Sync.rwMutexUnlock readerCount with
  | .panicNil => "panic"
  | .fatalUnlocked next => s!"fatal {next}"
  | .released next permits => s!"released {next} {permits}"
