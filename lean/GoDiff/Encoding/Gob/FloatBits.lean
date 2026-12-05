import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.FloatBits

def main : IO Unit := runTuple fun row => do
  let [word] := row | throw (IO.userError "expected one binary64 word")
  return toString (GoLean.Encoding.Gob.floatBits (← wordInput 64 word)).toNat
