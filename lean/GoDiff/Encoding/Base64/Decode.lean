import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base64.Decode

open GoLean.Encoding.Base64

private def render (bytes : List Nat) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let wide :: variant :: dstLength :: initialLength :: bytes := row
    | throw (IO.userError "expected width, variant, destination length, prefix length and bytes")
  let alphabet := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".toList.map Char.toNat
  let enc : Decoding := ⟨fun b => alphabet.idxOf? b,
    if variant == 1 || variant == 3 then none else some 61, variant == 2 || variant == 3⟩
  let bytes := bytes.map Int.toNat
  let initial := bytes.take initialLength.toNat
  let source := bytes.drop initialLength.toNat
  let decoded := decode enc (wide != 0) (List.replicate dstLength.toNat 165) source
  let (str, strErr) := decodeString enc (wide != 0) source
  let (appended, appendErr) := appendDecode enc (wide != 0) initial source
  let errFmt (value : Option Nat) := value.elim "-" toString
  return s!"{decoded.count} {errFmt decoded.failure} {render decoded.destination} / {errFmt strErr} {render str} / {errFmt appendErr} {render appended}"
