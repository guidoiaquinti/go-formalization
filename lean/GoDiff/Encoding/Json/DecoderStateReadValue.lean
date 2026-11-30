import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderStateReadValue

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let mode :: bytes := row | throw (IO.userError "expected cache mode")
  let src := bytes.map Int.toNat
  let cache : TokenPeek :=
    if mode == 1 then .position (Wire.consumeWhitespace src)
    else if mode == 2 then .failed "io" else .cold
  let render (r : Except String (List Nat) × Nat) :=
    match r with
    | (.error err, offset) => s!"{err}@{offset}"
    | (.ok raw, offset) => s!"{String.ofList (raw.map Char.ofNat)}@{offset}"
  let (result, after) := readDecoderStateValue src 0 cache
  let cacheText := match after with | .cold => "cold" | _ => "cached"
  let retry := if mode == 2 then " " ++ render (readDecoderStateValue src 0 after).1 else ""
  return s!"{render result} {cacheText}{retry}"
