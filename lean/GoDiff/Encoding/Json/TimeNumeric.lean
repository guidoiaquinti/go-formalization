import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.TimeNumeric

def main : IO Unit := runTuple fun row => do
  let [width, base] := row | throw (IO.userError "expected word width and time base")
  let word ← wordInput width.toNat base
  return toString (GoLean.Encoding.Json.timeIsNumeric word)
