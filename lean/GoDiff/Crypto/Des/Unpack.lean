import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Des.Unpack

def main : IO Unit := runTuple fun row => do
  let [word] := row | throw (IO.userError "expected one unsigned word")
  return toString (GoLean.Crypto.Des.unpack (← wordInput 64 word)).toNat
