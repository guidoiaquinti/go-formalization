import GoDiff.Math.Bits.Tuple
import GoLean.Math.Big.ValidateBinaryOperands

def main : IO Unit := runTuple fun row => do
  let [_, _] := row | throw (IO.userError "expected two operand fixture indices")
  match GoLean.Math.Big.validateBinaryOperands with
  | .ok () => return "no panic"
  | .error message => return message
