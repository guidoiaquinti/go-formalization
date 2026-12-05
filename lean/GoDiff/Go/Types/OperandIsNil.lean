import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.OperandIsNil

open GoLean.Go.Types.OperandIsNil

def main : IO Unit := runTuple fun row => do
  let receiver ← match row with
    | [-1] => pure none
    | [stored, canonical] => do
      let byte ← wordInput 8 stored
      pure (some ⟨byte, canonical == 1⟩)
    | _ => throw (IO.userError "expected operand mode and type identity or nil sentinel")
  return match isNil receiver with
  | .error () => "panic"
  | .ok result => toString result
