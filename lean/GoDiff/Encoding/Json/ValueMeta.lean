import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ValueMeta

open GoLean.Encoding.Json.ValueMeta

private def bit (b : Bool) : String := if b then "1" else "0"

def main : IO Unit := runTuple fun row => do
  let kind :: len :: zero :: isNil :: named :: methods :: bytes := row |
    throw (IO.userError "expected reflected value metadata and string bytes")
  return String.intercalate "|" [
    bit (isLegacyEmpty kind.toNat len.toNat (zero != 0) (isNil != 0)),
    toString (sliceLen kind.toNat len.toNat), bit (indirectType kind.toNat (named != 0)),
    bit (isAnyType methods.toNat), toString (len64 (bytes.map Int.toNat))]
