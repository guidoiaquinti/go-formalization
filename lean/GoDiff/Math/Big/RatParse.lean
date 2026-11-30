import GoLean.Math.Big.RatParse
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.RatParse

def main : IO Unit := runTuple fun row => do
  let receiver :: raw := row
    | throw (IO.userError "expected Rat receiver and spelling")
  return match setStringReceiver (receiver != 0) (raw.map Int.toNat) with
  | .error _ => "panic"
  | .ok none => "failed"
  | .ok (some q) => s!"{q.numerator}/{q.denominator}"
