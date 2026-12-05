import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Hex.Decoding

open GoLean.Encoding.Hex

private def bytes (value : List Nat) : String :=
  String.intercalate "," (value.map toString)

private def status : DecodeStatus → String
  | .ok => "ok"
  | .length => "length"
  | .shortBuffer => "panic"
  | .invalid b => s!"invalid:{b}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [1, byte] => return toString (toChar byte.toNat)
  | 0 :: len :: prefixLength :: capacity :: raw =>
    let src := raw.map Int.toNat
    let direct := decode (List.replicate len.toNat 126) src
    let (reuse, appended, appendStatus) :=
      appendDecode (List.replicate prefixLength.toNat 125) src capacity.toNat
    let (str, cap, strStatus) := decodeString src
    return s!"{direct.count}|{status direct.status}|{bytes direct.dst}|{if reuse then 1 else 0}|{status appendStatus}|{bytes appended}|{cap}|{status strStatus}|{bytes str}"
  | _ => throw (IO.userError "expected operation and operands")
