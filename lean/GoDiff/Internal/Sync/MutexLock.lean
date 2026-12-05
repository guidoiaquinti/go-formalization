import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.MutexLock

def main : IO Unit := runTuple fun row => do
  let [present, state] := row | throw (IO.userError "expected receiver presence and mutex state")
  let word := if present == 1 then some (BitVec.ofNat 32 state.toNat) else none
  return match GoLean.Internal.Sync.mutexLock word with
  | .panicNil => "panic"
  | .acquired after => s!"acquired {after.toNat}"
  | .slow initial => s!"slow {initial.toNat}"
