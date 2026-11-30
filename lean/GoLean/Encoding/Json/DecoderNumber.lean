import GoLean.Encoding.Json.Wire.NumberScan

namespace GoLean.Encoding.Json

inductive NumberOutcome where
  | done
  | invalid
  | eof
  | readError

open Wire.NumberScan

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L945-L969
def decoderConsumeNumber (buffered : List Nat) (resume state : Nat)
    (terminalReadError : Bool) (chunks : List (List Nat)) : Nat × NumberOutcome :=
  let scan := consumeNumberResumable buffered resume state
  if scan.status = .eof ∨ scan.position = buffered.length then
    match chunks with
    | next :: rest =>
      decoderConsumeNumber (buffered ++ next) scan.position scan.state terminalReadError rest
    | [] =>
      if terminalReadError then (0, .readError)
      else if scan.status = .ok then (scan.position, .done)
      else (0, .eof)
  else (scan.position, if scan.status = .ok then .done else .invalid)

theorem decoderConsumeNumber_terminalInteger :
    decoderConsumeNumber [49] 0 0 false [] = (1, .done) ∧
      decoderConsumeNumber [49] 0 0 true [] = (0, .readError) :=
  ⟨rfl, rfl⟩

theorem decoderConsumeNumber_truncatedFraction :
    decoderConsumeNumber [49, 46] 0 0 false [] = (0, .eof) := rfl

end GoLean.Encoding.Json
