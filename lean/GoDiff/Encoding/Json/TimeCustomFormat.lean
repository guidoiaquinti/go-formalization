import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.TimeCustomFormat

def main : IO Unit := runTuple fun row => do
  let [width, base] := row | throw (IO.userError "expected word width and time base")
  let word ← wordInput 64 base
  return toString (GoLean.Encoding.Json.timeHasCustomFormat width.toNat word)
