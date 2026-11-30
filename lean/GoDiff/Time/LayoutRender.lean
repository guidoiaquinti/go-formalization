import GoLean.Time.LayoutRender
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def bytes (a : Octets) : String := String.intercalate "," (a.map toString)

def main : IO Unit := runTuple fun row => do
  let width :: wall :: ext :: mode :: offset :: initialLen :: nameLen :: raw := row |
    throw (IO.userError "expected clock words and layout fields")
  let clock : ClockWords := ⟨← wordInput 64 wall, ← wordInput 64 ext⟩
  let raw := raw.map Int.toNat
  let initial := raw.take initialLen.toNat
  let tail := raw.drop initialLen.toNat
  let name := if mode == 0 then asciiText "UTC" else tail.take nameLen.toNat
  let layout := tail.drop nameLen.toNat
  let t : LocalFieldsInput := ⟨clock, mode == 0, none, ⟨"",offset⟩⟩
  return s!"{bytes (timeFormat width.toNat t name layout)}|{bytes (timeAppendFormat width.toNat t name initial layout)}|{bytes (timeAppendFormatGeneral width.toNat t name initial layout)}"
