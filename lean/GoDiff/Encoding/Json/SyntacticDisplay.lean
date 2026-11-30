import GoLean.Encoding.Json.SyntacticDisplay
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.SyntacticDisplay

private def encode (data : Bytes) : String :=
  "x" ++ String.ofList (data.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)

def main : IO Unit := runTuple fun row => do
  let present :: tag :: offset :: pointerSize :: data := row
    | throw (IO.userError "expected diagnostic metadata and bytes")
  let raw ← data.mapM fun b => (·.toNat) <$> wordInput 8 b
  let pointer := raw.take pointerSize.toNat
  let detail := raw.drop pointerSize.toNat
  let cause := match tag with
    | 0 => ErrorCause.absent
    | 1 => .message detail
    | 2 => .panic
    | 3 => .duplicate
    | 4 => .message ([119, 114, 97, 112, 58, 32] ++ "duplicate object member name".toUTF8.data.toList.map UInt8.toNat)
    | _ => .panic
  let receiver := if present == 0 then none else some (⟨offset, pointer, cause⟩ : SyntacticError)
  return ((syntacticErrorError receiver).map encode).getD "panic"
