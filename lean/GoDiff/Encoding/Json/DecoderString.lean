import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderString

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let split :: strict :: failed :: bytes := row | throw (IO.userError "missing string metadata")
  let bytes := bytes.map Int.toNat
  let chunks := (bytes.drop split.toNat).map (fun b => [b])
  let (scan, readError) := decoderConsumeString (bytes.take split.toNat) 0 0
    (strict != 0) (failed != 0) chunks
  let code := if readError then 4 else match scan.issue with
    | .ok => 0
    | .syntax _ => 1
    | .eof => 2
    | .utf8 => 3
  return s!"{scan.position} {scan.flags} {code}"
