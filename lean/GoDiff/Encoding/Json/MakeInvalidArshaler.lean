import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.JsontextReadValue
import GoLean.Encoding.Json.MakeInvalidArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let legacy :: raw := row | throw (IO.userError "expected error mode and input bytes")
  let (token, offset) := readJsontextValue (raw.map Int.toNat) 0
  let read := (token.map (fun bytes => bytes.headD 0), offset)
  let (marshal, unmarshal, offset) := makeInvalidArshaler (legacy == 1) 0 read
  return s!"{marshal}|{unmarshal}|{offset}"
