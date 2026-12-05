import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.Float64FromBits

def main : IO Unit := runTuple fun row => do
  let [word] := row | throw (IO.userError "expected one unsigned word")
  return toString (GoLean.Encoding.Gob.float64FromBits (← wordInput 64 word)).toNat
