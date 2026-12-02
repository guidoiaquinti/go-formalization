import GoLean.Encoding.Json.EncoderDelimWhitespace
import GoLean.Encoding.Json.ErrorClasses
import GoLean.Encoding.Json.StackPointer

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2/errors.go:126–130. Name storage is
already copied. The result gives the reported offset, pointer and cause. -/
def newMarshalErrorBefore (state : StackPointer.State) (offset : Nat)
    (commaSpace colonSpace multiline : Bool) (leading indent : Nat)
    (cause : ErrorClasses.ErrorKind) : Nat × Option (List Nat) × ErrorClasses.ErrorKind :=
  (offset + countEncoderDelimWhitespace state.machine colonSpace commaSpace multiline leading indent,
    StackPointer.appendStackPointer state [] 1, ErrorClasses.toUnexpectedEOF cause)

theorem newMarshalErrorBefore_eof (state : StackPointer.State) (offset leading indent : Nat)
    (comma colon multiline : Bool) :
    (newMarshalErrorBefore state offset comma colon multiline leading indent .directEOF).2.2 =
      .unexpectedEOF := rfl

theorem newMarshalErrorBefore_wrappedEOF (state : StackPointer.State) (offset leading indent : Nat)
    (comma colon multiline : Bool) :
    (newMarshalErrorBefore state offset comma colon multiline leading indent .wrappedEOF).2.2 =
      .wrappedEOF := rfl

end GoLean.Encoding.Json
