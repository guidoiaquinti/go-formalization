import GoLean.Math.Big.RatTextInput
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.RatTextInput

private def emit : Result → String
  | .success r => s!"{r.numerator}/{r.denominator}"
  | .panic => "panic"
  | .failure msg => "err:" ++ String.intercalate "," (msg.map toString)

def main : IO Unit := runTuple fun row => do
  let receiver :: verb :: failedToken :: raw := row
    | throw (IO.userError "expected Rat text adapter fixture")
  let text := raw.map Int.toNat
  let token := if failedToken != 0 then .error
    ("scripted Rat token failure".toList.map Char.toNat) else .ok text
  return s!"{emit (scan (receiver != 0) verb token)}|{emit (unmarshalText (receiver != 0) text)}"
