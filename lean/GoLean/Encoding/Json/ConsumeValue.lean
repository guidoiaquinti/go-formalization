import GoLean.Encoding.Json.ConsumeArray
import GoLean.Encoding.Json.DecoderLiteral
import GoLean.Encoding.Json.ValueTokens

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/jsontext/decode.go:857–901.
Models literal retries and the buffered simple-string and literal-array
paths. The returned size is relative to the value start. -/
def consumeDecoderValue (buffered : List Nat) (failed : Bool) (chunks : List (List Nat)) :
    Nat × LiteralOutcome :=
  let kind := ValueTokens.normalize (buffered.headD 0)
  match kind with
  | 110 => decoderConsumeLiteral [110, 117, 108, 108] buffered failed chunks
  | 102 => decoderConsumeLiteral [102, 97, 108, 115, 101] buffered failed chunks
  | 116 => decoderConsumeLiteral [116, 114, 117, 101] buffered failed chunks
  | 34 =>
    let size := Wire.consumeSimpleString buffered
    (size, if size == 0 then .mismatch else .done)
  | 91 =>
    let (size, status) := consumeArray buffered 0 1
    (size, if status == "ok" then .done else if status == "eof" then .eof else .mismatch)
  | _ => (0, .mismatch)

theorem consumeDecoderValue_refilledTrue (failed : Bool) :
    consumeDecoderValue [116, 114] failed [[117, 101, 44]] = (4, .done) := rfl

theorem consumeDecoderValue_incompleteTrue (failed : Bool) :
    consumeDecoderValue [116, 114] failed [] =
      (2, if failed then .readError else .eof) := rfl

end GoLean.Encoding.Json
