import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Dsa.FermatInverse

def main : IO Unit := runTuple fun row => do
  let [base, modulus] := row | throw (IO.userError "expected base and modulus")
  return toString (GoLean.Crypto.Dsa.fermatInverse base modulus.toNat)
