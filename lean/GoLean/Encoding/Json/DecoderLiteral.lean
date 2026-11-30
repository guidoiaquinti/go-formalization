import GoLean.Encoding.Json.Wire.Diagnostics

namespace GoLean.Encoding.Json

inductive LiteralOutcome where
  | done
  | mismatch
  | eof
  | readError

-- A successful fetch extends the buffer and retries from the same absolute
-- starting position. A failed fetch returns the matched prefix position.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L907-L923
def decoderConsumeLiteral (literal buffered : List Nat) (terminalReadError : Bool)
    (chunks : List (List Nat)) : Nat × LiteralOutcome :=
  let (n, _) := Wire.consumeLiteral buffered literal
  if n == literal.length then (n, .done)
  else if n < buffered.length then (n, .mismatch)
  else match chunks with
  | next :: rest => decoderConsumeLiteral literal (buffered ++ next) terminalReadError rest
  | [] => (n, if terminalReadError then .readError else .eof)

theorem decoderConsumeLiteral_bufferedNull (failed : Bool) (chunks : List (List Nat)) :
    decoderConsumeLiteral [110, 117, 108, 108] [110, 117, 108, 108, 120] failed chunks =
      (4, .done) := by
  cases chunks <;> rfl

theorem decoderConsumeLiteral_truncatedNull (failed : Bool) :
    decoderConsumeLiteral [110, 117, 108, 108] [110, 117] failed [] =
      (2, if failed then .readError else .eof) := rfl

end GoLean.Encoding.Json
