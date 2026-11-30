import GoLean.Encoding.Json.Wire.StringRead

namespace GoLean.Encoding.Json

open Wire.StringRead

-- The Boolean result marks a failed reader fetch. The scan retains the
-- cursor and flags so a successful fetch can resume without rescanning.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/decode.go#L925-L943
def decoderConsumeString (buffered : List Nat) (flags pos : Nat) (strict failed : Bool)
    (chunks : List (List Nat)) : Consumed × Bool :=
  let scan := consumeStringResumable flags buffered pos strict
  if scan.issue = .eof then
    match chunks with
    | [] => (scan, failed)
    | next :: rest =>
      decoderConsumeString (buffered ++ next) scan.flags scan.position strict failed rest
  else (scan, false)

theorem decoderConsumeString_truncated (failed : Bool) :
    decoderConsumeString [34, 97] 0 0 true failed [] = (⟨2, 0, .eof⟩, failed) := rfl

theorem decoderConsumeString_resumes :
    decoderConsumeString [34, 97] 0 0 true true [[34]] = (⟨3, 0, .ok⟩, false) := rfl

end GoLean.Encoding.Json
