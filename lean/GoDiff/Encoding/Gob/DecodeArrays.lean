import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecodeArrays

open GoLean.Encoding.Gob

private def resultText (result : List Int × Nat) : String :=
  String.intercalate "," (result.1.map toString) ++ ":" ++ toString result.2

def main : IO Unit := runTuple fun row => do
  let op :: count :: bytes := row | throw (IO.userError "incomplete array profile")
  let payload := bytes.map Int.toNat
  if op == 0 then
    match decoderDecodeArray payload count.toNat with
    | .error message => return message
    | .ok result => return resultText result
  else
    let some result := decoderDecodeArrayHelper payload count.toNat |
      throw (IO.userError "incomplete canonical array elements")
    return resultText result
