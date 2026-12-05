import GoDiff.Math.Bits.Tuple
import GoLean.Errors.Unwrap

open GoLean.Errors

def main : IO Unit := runTuple fun row => do
  let assertion ← match row with
    | [0] => pure UnwrapAssertion.mismatch
    | [1, 0] => pure (.single none)
    | [1, 1] => pure (.single (some none))
    | [1, 2, id] => pure (.single (some (some id.toNat)))
    | _ => throw (IO.userError "expected unwrap assertion and delegated outcome")
  let (calls, result) := unwrapError assertion
  return match result with
  | none => s!"{calls} panic"
  | some none => s!"{calls} nil"
  | some (some id) => s!"{calls} result {id}"
