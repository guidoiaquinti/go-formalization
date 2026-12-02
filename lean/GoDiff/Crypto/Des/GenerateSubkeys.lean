import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Des.GenerateSubkeys

def main : IO Unit := runTuple fun row => do
  let 0 :: bytes := row | throw (IO.userError "expected key fixture")
  let key ← bytes.mapM (wordInput 8)
  match GoLean.Crypto.Des.generateSubkeys key with
  | none => return "panic"
  | some rounds => return String.intercalate " " (rounds.map fun word => toString word.toNat)
