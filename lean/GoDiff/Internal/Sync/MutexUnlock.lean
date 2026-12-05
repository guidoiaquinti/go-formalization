import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.MutexUnlock

private def render : GoLean.Internal.Sync.MutexUnlockResult → String
  | .panicNil => "panic"
  | .fatalUnlocked _ => "fatal"
  | .released after permits _ => s!"{after.toNat} {permits}"

def main : IO Unit := runTuple fun row => do
  let [present, state] := row | throw (IO.userError "expected receiver presence and mutex state")
  let word := BitVec.ofNat 32 state.toNat
  if present == 0 then return render (GoLean.Internal.Sync.mutexUnlock none)
  let unlock := GoLean.Internal.Sync.mutexUnlock (some word)
  let slow := GoLean.Internal.Sync.mutexUnlockSlow (word - 1)
  return s!"{render unlock} | {render slow}"
