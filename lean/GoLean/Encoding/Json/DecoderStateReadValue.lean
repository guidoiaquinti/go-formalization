import GoLean.Encoding.Json.DecoderStateReadToken
import GoLean.Encoding.Json.JsontextReadValue

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/decode.go:681–777, for buffered
root values in the existing Boolean, null and array model. A positive
peek position is assumed to point to the first byte of the value. -/
def readDecoderStateValue (input : List Nat) (offset : Nat) (peek : TokenPeek) :
    (Except String (List Nat) × Nat) × TokenPeek :=
  let result := match peek with
    | .cold => readJsontextValue input offset
    | .failed err => (.error err, offset)
    | .position pos =>
      match readJsontextValue input pos with
      | (.ok raw, next) => (.ok raw, next)
      | (.error err, _) => (.error err, offset)
  (result, .cold)

theorem readDecoderStateValue_failedPeek (input : List Nat) (offset : Nat) (err : String) :
    readDecoderStateValue input offset (.failed err) = ((.error err, offset), .cold) := rfl

theorem readDecoderStateValue_malformedPeek (input : List Nat) (offset pos stop : Nat)
    (err : String) (failed : readJsontextValue input pos = (.error err, stop)) :
    readDecoderStateValue input offset (.position pos) = ((.error err, offset), .cold) := by
  simp [readDecoderStateValue, failed]

end GoLean.Encoding.Json
