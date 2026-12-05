import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecodeStructValues

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: preset :: bytes =>
    let prior := if preset == 1 then some 91 else none
    let some r := decoderDecodeStruct (bytes.map Int.toNat) prior (-81) |
      throw (IO.userError "incomplete canonical struct")
    return s!"{(r.a.map toString).getD "nil"}:{r.b}:{r.remaining}"
  | 1 :: isStruct :: bytes =>
    let some remaining := decoderDecodeIgnoredValue (bytes.map Int.toNat) (isStruct == 1) |
      throw (IO.userError "incomplete canonical discard")
    return toString remaining
  | _ => throw (IO.userError "incomplete Gob profile")
