import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DurationNumeric

def main : IO Unit := runTuple fun row => do
  let [base] := row | throw (IO.userError "expected one duration base")
  let word ← wordInput 64 base
  return toString (GoLean.Encoding.Json.durationIsNumeric (UInt64.ofNat word.toNat))
