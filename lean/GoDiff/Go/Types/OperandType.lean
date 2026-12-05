import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.OperandType

open GoLean.Go.Types.OperandType

def main : IO Unit := runTuple fun row => do
  let input ← match row with
    | [-1] => pure none
    | [mode, typeId] => pure (some ⟨← wordInput 8 mode, typeId⟩)
    | _ => throw (IO.userError "expected operand mode and type identity")
  return match operandType input with
  | .error () => "panic"
  | .ok identity => toString identity
