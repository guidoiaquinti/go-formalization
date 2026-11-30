import GoLean.Encoding.Json.OptionMarkers
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.OptionMarkers

private def noEffect : Unit → String
  | () => "ok"

def main : IO Unit := runTuple fun row => do
  let present :: enable :: byteLimit :: depth :: valueLen :: raw := row
    | throw (IO.userError "expected option configuration")
  let bytes ← raw.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let marker := experimentalSupportFormatTag (enable == 1)
  let same := experimentalSupportFormatTag (enable == 1) == marker
  let distinct := experimentalSupportFormatTag (enable != 1) != marker
  let read := ((supportFormatTag (some marker)).map toString).getD "panic"
  let nilRead := ((supportFormatTag none).map toString).getD "panic"
  let state := if present == 0 then none else some 1
  return String.intercalate " " [
    noEffect (structJSONOptions state), noEffect (byteLimitJSONOptions (BitVec.ofInt 64 byteLimit)),
    noEffect (depthLimitJSONOptions depth), noEffect (indentJSONOptions (bytes.take valueLen.toNat)),
    noEffect (indentPrefixJSONOptions (bytes.drop valueLen.toNat)),
    toString same, toString distinct, read, nilRead
  ]
