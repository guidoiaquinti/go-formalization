import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.EncoderStateWriteToken

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [kind, accepted, failed] := row | throw (IO.userError "expected three fields")
  let bytes := if kind == 0 then [110,117,108,108]
    else if kind == 1 then [102,97,108,115,101] else [116,114,117,101]
  let (state, flush) := writeEncoderStateLiteral {} 0 64 bytes
    (fun body => (if failed == 1 then accepted.toNat else body.length, failed == 1))
  return s!"{(TokenStack.depthLength state).2} {flush.offset} {flush.failed}|" ++
    ((String.ofList (flush.pending.map Char.ofNat)).replace "\n" "\\n") ++ "|" ++
    String.intercalate "," (flush.sent.map toString)
