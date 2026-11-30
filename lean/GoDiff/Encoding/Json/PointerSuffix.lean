import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.PointerSuffix

def main : IO Unit := runTuple fun row => do
  let n :: bytes := row | throw (IO.userError "missing prefix length")
  let bytes := bytes.map Int.toNat
  let result := GoLean.Encoding.Json.appendPointerSuffix (bytes.take n.toNat) (bytes.drop n.toNat)
  return String.intercalate "," (result.map toString)
