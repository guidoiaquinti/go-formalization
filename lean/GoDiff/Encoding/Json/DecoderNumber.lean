import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderNumber

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let split :: fail :: bytes := row | throw (IO.userError "missing number metadata")
  let bytes := bytes.map Int.toNat
  let chunks := (bytes.drop split.toNat).map (fun b => [b])
  let (n, result) := decoderConsumeNumber (bytes.take split.toNat) 0 0 (fail != 0) chunks
  let code := match result with
    | .done => 0
    | .invalid => 1
    | .eof => 2
    | .readError => 3
  return s!"{n} {code}"
