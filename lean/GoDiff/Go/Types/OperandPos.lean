import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.OperandPos

open GoLean.Go.Types.OperandPos

def main : IO Unit := runTuple fun row => do
  let receiver : Option (Operand Int) ← match row with
    | [-1] => pure none
    | [mode, kind, value] =>
      let stored ← wordInput 8 mode
      let expression : Option (Unit → Except Int Int) ← match kind with
        | 0 => pure none
        | 1 | 2 => pure (some fun _ => .ok value)
        | 3 | 4 => pure (some fun _ => .error value)
        | _ => throw (IO.userError "unknown operand expression")
      pure (some ⟨stored, expression⟩)
    | _ => throw (IO.userError "expected operand profile")
  let (delegated, outcome) := operandPos receiver
  return match outcome with
  | .position value => s!"{if delegated then 1 else 0} pos {value}"
  | .receiverPanic => "0 receiver-panic"
  | .expressionPanic value => s!"{if delegated then 1 else 0} expression-panic {value}"
