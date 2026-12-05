import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.OperandTypes

open GoLean.Go.Types.OperandTypes

def main : IO Unit := runTuple fun row => do
  let 0 :: fields := row | throw (IO.userError "expected operand profile")
  let operands := fields.map fun id => if id < 0 then none else some id.toNat
  return match operandTypes operands with
  | .error () => "panic"
  | .ok none => "nil"
  | .ok (some types) => String.intercalate "," (types.map toString)
