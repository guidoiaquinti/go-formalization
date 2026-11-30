import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderLiteral

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let id :: split :: fail :: bytes := row | throw (IO.userError "missing literal metadata")
  let literal := #["null", "true", "false"][id.toNat]!.toUTF8.data.toList.map UInt8.toNat
  let bytes := bytes.map Int.toNat
  let chunks := if split.toNat < bytes.length then [bytes.drop split.toNat] else []
  let (n, result) := decoderConsumeLiteral literal (bytes.take split.toNat) (fail != 0) chunks
  let code := match result with
    | .done => 0
    | .mismatch => 1
    | .eof => 2
    | .readError => 3
  return s!"{n} {code}"
