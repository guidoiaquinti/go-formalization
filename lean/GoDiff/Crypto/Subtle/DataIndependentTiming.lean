import GoLean.Crypto.Subtle.DataIndependentTiming
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Subtle.DataIndependentTiming

private def bit (b : Bool) : String := if b then "1" else "0"

private def nested (supported : Bool) (issue : Nat) :
    (depth : Nat) → (fault : Nat) → Bool → Outcome
  | 0, _, active => ⟨[], 0, active⟩
  | depth + 1, fault, active =>
    withDataIndependentTiming supported active fun inside =>
      if fault == 1 && issue == 2 then ⟨[], issue, inside⟩
      else if fault == 1 then ⟨[inside, inside], issue, inside⟩
      else
        let deeper := nested supported issue depth (fault-1) inside
        let tail := if deeper.failure == 0 then [deeper.active] else []
        ⟨inside :: inside :: (deeper.trace ++ tail), deeper.failure, deeper.active⟩

def main : IO Unit := runTuple fun row => do
  let [enabled, start, depth, fault, issue] := row
    | throw (IO.userError "expected DIT operation row")
  let supported := enabled != 0
  let initial := start != 0
  let output := nested supported issue.toNat depth.toNat fault.toNat initial
  let previous := (setDITEnabled initial).2
  return s!"{String.intercalate "" (output.trace.map bit)}:{output.failure}:{bit output.active}:{bit previous}:{bit (setDITDisabled initial)}"
