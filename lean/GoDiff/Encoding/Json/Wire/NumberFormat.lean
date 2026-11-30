import GoLean.Encoding.Json.Wire.NumberFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.Wire.NumberFormat
open GoLean.Encoding.Json.Wire.NumberScan (Status)

private def encode (bytes : Bytes) : String :=
  String.intercalate "," (bytes.map toString)

private def formatResult : Except String Bytes → String
  | .ok bytes => encode bytes
  | .error diagnostic => diagnostic

private def statusText : Status → String
  | .ok => "ok"
  | .eof => "eof"
  | .invalid => "invalid"

def main : IO Unit := runTuple fun row => do
  let width :: word :: flags :: prefixLength :: raw := row | throw (IO.userError "expected number format row")
  let value ← wordInput 64 word
  let bytes ← raw.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let dst := bytes.take prefixLength.toNat
  let src := bytes.drop prefixLength.toNat
  let (output, n, status) := reformatNumber dst src (flags % 2 == 1) (flags ≥ 2)
  return s!"{formatResult (appendFloat dst value width.toNat)}|{formatResult (publicAppendFloat dst value width.toNat)}|{encode output}|{n}|{statusText status}"
