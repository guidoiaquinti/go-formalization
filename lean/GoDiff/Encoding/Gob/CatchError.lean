import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.CatchError

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let [slotToken, eventTag, payload] := row
    | throw (IO.userError "expected destination, event kind and payload")
  let slot := if slotToken < 0 then none else some slotToken
  let event : RecoveredError Int Int ← match eventTag with
    | 0 => pure .none
    | 1 => pure (.wrapped ⟨payload⟩)
    | 2 => pure (.foreign payload)
    | _ => throw (IO.userError "unknown recovery event")
  let (status, next) := gobCatchError slot event
  let code := next.getD (-1)
  return match status with
    | .returned => s!"return {code}"
    | .nilDestination => s!"nilDestination {code}"
    | .repanicked value => s!"foreign {value} {code}"
