import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Hex.Encoding

open GoLean.Encoding.Hex

private def bytes (value : List Nat) : String :=
  String.intercalate "," (value.map toString)

def main : IO Unit := runTuple fun row => do
  match row with
  | [1, byte] => return invalidByteError byte.toNat
  | 0 :: len :: prefixLength :: capacity :: raw =>
    let src := raw.map Int.toNat
    let (count, dst) := encode (List.replicate len.toNat 126) src
    let backing := (List.range capacity.toNat).map (fun i => (i + 125) % 256)
    let appended := appendEncode backing src prefixLength.toNat
    return s!"{count.elim "panic" toString}|{bytes dst}|{if appended.reused then 1 else 0}|{bytes appended.bytes}|{bytes appended.oldBacking}|{bytes (encodeToString src)}"
  | _ => throw (IO.userError "expected operation and operands")
