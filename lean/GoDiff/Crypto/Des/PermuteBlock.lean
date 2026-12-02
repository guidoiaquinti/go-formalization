import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Des.PermuteBlock

def main : IO Unit := runTuple fun row => do
  let src :: indices := row | throw (IO.userError "expected source word and indices")
  let word ← wordInput 64 src
  let permutation ← indices.mapM (wordInput 8)
  let selected := GoLean.Crypto.Des.permuteBlock word permutation
  let initial := GoLean.Crypto.Des.permuteInitialBlock word
  let final := GoLean.Crypto.Des.permuteFinalBlock word
  return s!"{selected.toNat}|{initial.toNat}|{final.toNat}"
