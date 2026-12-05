import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.OperandInvalidate

open GoLean.Go.Types.OperandInvalidate

def main : IO Unit := runTuple fun row => do
  let input ← match row with
    | [-1] => pure none
    | [mode, metadata] =>
      pure (some ⟨← wordInput 8 mode, metadata⟩)
    | _ => throw (IO.userError "expected operand mode and metadata token")
  return match invalidate input with
  | .error () => "panic"
  | .ok value => s!"{value.mode.toNat} {value.metadata}"
