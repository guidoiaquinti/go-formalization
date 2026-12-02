import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.IsZero

def main : IO Unit := runTuple fun row => do
  let 0 :: bytes := row | throw (IO.userError "expected byte fixture")
  let input ← bytes.mapM (wordInput 8)
  return toString (GoLean.Crypto.Ecdh.isZero input)
