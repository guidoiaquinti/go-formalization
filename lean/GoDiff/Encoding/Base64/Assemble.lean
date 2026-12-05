import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base64.Assemble

open GoLean.Encoding.Base64

def main : IO Unit := runTuple fun row => do
  let [a,b,c,d,e,f,g,h] ← row.mapM (wordInput 8)
    | throw (IO.userError "expected eight indices")
  let (small, smallOK) := assemble32 a b c d
  let (large, largeOK) := assemble64 a b c d e f g h
  return s!"{small.toNat} {smallOK} {large.toNat} {largeOK}"
