import GoLean.Encoding.Json.JsontextReadToken

namespace GoLean.Encoding.Json

inductive TokenPeek where
  | cold
  | position (pos : Nat)
  | failed (err : String)

/-- Go 1.27.0 encoding/json/jsontext/decode.go:472–664.
The cache is supplied by the caller. A cached position is positive and
its delimiter has already been validated by PeekKind. -/
def readDecoderStateToken (input : List Nat) (offset : Nat) (stack : TokenStack.Machine)
    (peek : TokenPeek) : Except String (Nat × Nat × TokenStack.Machine) × TokenPeek :=
  let result := match peek with
    | .cold => readJsontextToken input offset stack
    | .failed err => .error err
    | .position pos =>
      match input[pos]? with
      | none => .error "syntax"
      | some kind => readJsontextTokenAt input pos kind stack
  (result, .cold)

theorem readDecoderStateToken_failedPeek (input : List Nat) (offset : Nat)
    (stack : TokenStack.Machine) (err : String) :
    readDecoderStateToken input offset stack (.failed err) = (.error err, .cold) := rfl

theorem readDecoderStateToken_positivePeek (input : List Nat) (offset pos kind : Nat)
    (stack : TokenStack.Machine) (atPos : input[pos]? = some kind) :
    readDecoderStateToken input offset stack (.position pos) =
      (readJsontextTokenAt input pos kind stack, .cold) := by
  simp [readDecoderStateToken, atPos]

end GoLean.Encoding.Json
