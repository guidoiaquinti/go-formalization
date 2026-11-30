import GoLean.Go.Constant.MakeFloat64
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

def main : IO Unit := runTuple fun row => do
  let [raw] := row | throw (IO.userError "expected one binary64 word")
  let word ← wordInput 64 raw
  return match makeFloat64 word with
  | none => "unknown"
  | some r => s!"{r.n}/{r.d}"
