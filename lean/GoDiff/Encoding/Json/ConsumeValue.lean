import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ConsumeValue

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let split :: flag :: bytes := row | throw (IO.userError "expected split, reader flag and bytes")
  let input := bytes.map Int.toNat
  let rest := input.drop split.toNat
  let (size, result) := consumeDecoderValue (input.take split.toNat) (flag == 1)
    (if rest.isEmpty then [] else [rest])
  let code : Nat := match result with
    | .done => 0
    | .mismatch => 1
    | .eof => 2
    | .readError => 3
  return s!"{size} {code}"
