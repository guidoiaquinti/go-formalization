import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Des.KsRotate

def main : IO Unit := runTuple fun row => do
  let [word] := row | throw (IO.userError "expected one unsigned word")
  let rounds := GoLean.Crypto.Des.ksRotate (← wordInput 32 word)
  return String.intercalate " " (rounds.map fun round => toString round.toNat)
