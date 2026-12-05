import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintHexOptions

open GoLean.Runtime.PrintHexOptions

def main : IO Unit := runTuple fun row => do
  let [include0x, minDigits, value] := row | throw (IO.userError "expected prefix flag, width and value")
  let unsigned ← wordInput 64 value
  return String.ofList (printhexopts (include0x == 1) minDigits unsigned.toNat)
