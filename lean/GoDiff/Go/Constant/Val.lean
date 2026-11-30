import GoLean.Go.Constant.Val
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def render (observation : Except StringFault ValOutput) : String :=
  match observation with
  | .error _ => "panic"
  | .ok (.bool b) => s!"bool:{b}"
  | .ok (.int64 n) => s!"int64:{n}"
  | .ok (.string bytes (.leaf _)) => "string:" ++ String.intercalate "," (bytes.map toString)
  | .ok (.string _ _) => "unflattened"
  | .ok (.bigInt id) => "int:" ++ (id.map toString).getD "nil"
  | .ok (.bigRat id) => "rat:" ++ (id.map toString).getD "nil"
  | .ok (.bigFloat id) => "float:" ++ (id.map toString).getD "nil"
  | .ok .nilInterface => "nil"

def main : IO Unit := runTuple fun row => do
  let n :: split :: flags :: raw := row | throw (IO.userError "expected Val operands")
  let left := (raw.take split.toNat).map Int.toNat
  let right := (raw.drop split.toNat).map Int.toNat
  let stringVal := if flags.toNat.testBit 0 then none else
    some (.concat (.leaf left) (.leaf right))
  let id := fun bit => if flags.toNat.testBit bit then none else some bit
  let inputs : List ValInput := [
    .bool (flags.toNat.testBit 4), .string stringVal, .int64 n,
    .bigInt (id 1), .bigRat (id 2), .bigFloat (id 3), .complex, .unknown, .nilValue]
  return String.intercalate "|" (inputs.map fun v => render (constantVal v))
