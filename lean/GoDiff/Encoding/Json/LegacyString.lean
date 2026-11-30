import GoLean.Encoding.Json.LegacyString
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json

private def output (bytes : LegacyBytes) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let rune :: mode :: typeMode :: nameLen :: raw := row |
    throw (IO.userError "expected rune, receiver states, field name length and bytes")
  let name := (raw.take nameLen.toNat).map Int.toNat
  let input := (raw.drop nameLen.toNat).map Int.toNat
  let typ := match typeMode.toNat with
    | 0 => none
    | 1 => some [105, 110, 116]
    | _ => some [42, 105, 110, 116]
  let utfError := invalidUTF8Error (if mode == 0 then none else some input)
  let fieldError := unmarshalFieldError (if mode == 0 then none else some ⟨input, name, typ⟩)
  return s!"{output (numberString input)}|{output (delimString (BitVec.ofInt 32 rune))}|{(utfError.map output).getD "panic"}|{(fieldError.map output).getD "panic"}"
