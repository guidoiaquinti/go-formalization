import GoLean.Runtime.StringOrder
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.StringOrder

private def visible (x y : Bytes) : Operand → String
  | .first => if x.isEmpty then "empty" else "first"
  | .second => if y.isEmpty then "empty" else "second"

def main : IO Unit := runTuple fun row => do
  let size :: bytes := row | throw (IO.userError "expected leading byte-string length")
  let x ← (bytes.take size.toNat).mapM (wordInput 8)
  let y ← (bytes.drop size.toNat).mapM (wordInput 8)
  return s!"{visible x y (strmin x y)}|{visible x y (strmax x y)}"
