import GoLean.Encoding.Json.TokenStack
import GoLean.Encoding.Json.EncoderFlush

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/encode.go:347–432.
Specialized to a valid root token stack, Boolean or null input, and an
ordinary writer. The token transition commits before the writer is called. -/
def writeEncoderStateLiteral (stack : TokenStack.Machine) (offset capacity : Nat)
    (literal : List Nat) (respond : List Nat → Nat × Bool) :
    TokenStack.Machine × FlushResult :=
  let next := (TokenStack.appendLiteral stack).2
  let flushed := encoderFlush (.ordinary respond) next.last 1 offset capacity false literal
  (next, flushed)

theorem writeEncoderStateLiteral_partialNull (n : Nat) :
    let literal := [110, 117, 108, 108]
    let (stack, flush) := writeEncoderStateLiteral {} 0 64 literal (fun _ => (n, true))
    (TokenStack.depthLength stack).2 = 1 ∧ flush.offset = n ∧
      flush.pending = (literal ++ [10]).drop n ∧ flush.failed = true := by
  refine ⟨rfl, ?_, rfl, rfl⟩
  exact Nat.zero_add n

end GoLean.Encoding.Json
