import GoLean.Encoding.Json.JsontextWriteValue
import GoLean.Encoding.Json.EncoderFlush

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/encode.go:527–605.
Root Boolean, null and flat array writes from an empty pending buffer.
A validated array pushes and pops immediately, advancing the root count
once, just like a literal. A syntax error still updates the size tracker. -/
def writeEncoderStateValue (stack : TokenStack.Machine) (maxValue offset capacity : Nat)
    (input : List Nat) (respond : List Nat → Nat × Bool) :
    Bool × Nat × TokenStack.Machine × FlushResult :=
  let maxValue := maxValue ||| input.length
  let (valid, staged) := writeJsontextValue false [] input false
  if !valid then (false, maxValue, stack, ⟨offset, [], [], false, false⟩)
  else
    let next := (TokenStack.appendLiteral stack).2
    (true, maxValue, next, encoderFlush (.ordinary respond) next.last 1 offset capacity false staged)

theorem writeEncoderStateValue_syntaxUpdatesSize (stack : TokenStack.Machine)
    (size offset capacity : Nat) (input : List Nat) (respond : List Nat → Nat × Bool)
    (invalid : writeJsontextValue false [] input false = (false, [])) :
    writeEncoderStateValue stack size offset capacity input respond =
      (false, size ||| input.length, stack, ⟨offset, [], [], false, false⟩) := by
  simp [writeEncoderStateValue, invalid]

end GoLean.Encoding.Json
