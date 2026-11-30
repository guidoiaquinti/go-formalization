import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.WrapObjectName

def main : IO Unit := runTuple fun row => do
  let mode :: n :: bytes := row | throw (IO.userError "missing object name metadata")
  let bytes := bytes.map Int.toNat
  let suffix := if mode == 3 then some (bytes.take n.toNat) else none
  let (reused, out) := GoLean.Encoding.Json.wrapWithObjectName suffix (bytes.drop n.toNat)
  return s!"{reused}|" ++ String.intercalate "," (out.map toString)
