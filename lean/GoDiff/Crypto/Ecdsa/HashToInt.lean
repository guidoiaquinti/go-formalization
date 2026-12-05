import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.HashToInt

def main : IO Unit := runTuple fun row => do
  let bits :: bytes := row | throw (IO.userError "expected order width and hash bytes")
  return toString (GoLean.Crypto.Ecdsa.hashToInt bits.toNat (← bytes.mapM (wordInput 8)))
