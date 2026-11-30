import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderDecode

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [mode] := row | throw (IO.userError "expected decode fixture")
  let read : Except String Int :=
    if mode == 0 then .error "eof" else if mode == 1 then .error "syntax"
    else if mode == 2 then .error "truncated" else .ok 1
  let cached := if mode == 4 then some "eof" else if mode == 5 then some "syntax" else none
  let normalize (err : String) := if err == "truncated" then "unexpected EOF" else err
  let (state, first) := decoderDecode {cached, peeked := cached.isSome} read normalize
    (fun n => if mode == 3 then .error "type" else .ok n)
  let (_, second) := decoderDecode state (.ok (2 : Int)) normalize Except.ok
  let result : Except String Int → String
    | .ok value => toString value
    | .error err => err
  return result first ++ "|" ++ result second
