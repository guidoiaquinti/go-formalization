import GoLean.Time.RFC3339Encode
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def bytes (raw : List Nat) := String.intercalate "," (raw.map toString)

private def out : Except String (List Nat) → String
  | .ok raw => bytes raw
  | .error message => "error:" ++ message

private def backing (b : ByteAppend) := s!"{bytes b.backing}:{b.shared}"

def main : IO Unit := runTuple fun row => do
  let width :: wall :: ext :: offset :: utc :: nano :: length :: raw := row |
    throw (IO.userError "expected timestamp and buffer fields")
  let t : LocalFieldsInput := ⟨⟨← wordInput 64 wall, ← wordInput 64 ext⟩,utc != 0,none,⟨"",offset⟩⟩
  let width := width.toNat
  let raw := raw.map Int.toNat
  let b : ByteAppend := ⟨raw.take length.toNat,raw,true⟩
  let regular := appendRFC3339 width t b (nano != 0)
  let strict := appendStrictRFC3339 width t b
  let (customBacking, custom) := timeAppendTo width t b "custom: "
  let (text, appendText) := timeAppendText width t b
  let annotated := fun (observed : ByteAppend) (result : Except String (List Nat)) =>
    out result ++ ":" ++ (match result with
      | .error _ => bytes observed.backing ++ ":false"
      | .ok _ => backing observed)
  return String.intercalate "|" [
    bytes regular.visible ++ ":" ++ backing regular,
    bytes strict.buffer.visible ++ ":" ++ backing strict.buffer ++ ":" ++ strict.failure.getD "",
    annotated customBacking custom, annotated text appendText,
    out (timeMarshalText width t),out (timeMarshalJSON width t)]
