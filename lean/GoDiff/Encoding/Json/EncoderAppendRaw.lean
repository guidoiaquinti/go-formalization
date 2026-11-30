import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.EncoderAppendRaw

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let space :: stringKind :: safe :: fail :: body := row
    | throw (IO.userError "expected options followed by raw bytes")
  let state := (TokenStack.appendLiteral (TokenStack.pushArray {}).2).2
  let out := [91, 110, 117, 108, 108]
  let result := encoderAppendRaw (stringKind == 1) (safe == 1) (space == 1) out state
    (fun prefixBytes => if fail == 1 then .error "callback" else .ok (prefixBytes ++ body.map Int.toNat))
  return match result with
    | .error err => err
    | .ok (bytes, _) => String.ofList (bytes.map Char.ofNat)
