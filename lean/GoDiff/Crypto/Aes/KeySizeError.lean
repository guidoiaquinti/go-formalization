import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.KeySizeError

def main : IO Unit := runTuple fun row => do
  let [width, value] := row | throw (IO.userError "expected native width and key size")
  return GoLean.Crypto.Aes.keySizeError width.toNat value ++ "|" ++
    GoLean.Crypto.Internal.Fips140.Aes.keySizeError width.toNat value
