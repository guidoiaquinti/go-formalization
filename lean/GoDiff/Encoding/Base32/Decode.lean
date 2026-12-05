import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base32.Decode

open GoLean.Encoding.Base32

private def render (bytes : List Nat) (failure : Option Nat) : String :=
  String.intercalate " " (failure.elim "-" toString :: toString bytes.length :: bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let variant :: initialLength :: bytes := row
    | throw (IO.userError "expected variant, prefix length and bytes")
  let alphabet := (if variant < 2 then "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567" else "0123456789ABCDEFGHIJKLMNOPQRSTUV").toList.map Char.toNat
  let enc : Decoding := ⟨fun b => alphabet.idxOf? b,
    if variant % 2 == 0 then some 61 else none⟩
  let bytes := bytes.map Int.toNat
  let source := bytes.drop initialLength.toNat
  let core := decodeCore enc (stripNewlines source)
  let (decoded, failure) := decode enc source
  let (str, strErr) := decodeString enc source
  let (appended, appendErr) := appendDecode enc (bytes.take initialLength.toNat) source
  return s!"{core.ended} {render core.bytes core.failure} / {render decoded failure} / {render str strErr} / {render appended appendErr}"
