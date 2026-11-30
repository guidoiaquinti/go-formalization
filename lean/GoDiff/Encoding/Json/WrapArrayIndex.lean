import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.WrapArrayIndex

def main : IO Unit := runTuple fun row => do
  let mode :: index :: bytes := row | throw (IO.userError "missing array index")
  let suffix := if mode == 3 then some (bytes.map Int.toNat) else none
  let (reused, out) := GoLean.Encoding.Json.wrapWithArrayIndex suffix index
  return s!"{reused}|" ++ String.intercalate "," (out.map toString)
