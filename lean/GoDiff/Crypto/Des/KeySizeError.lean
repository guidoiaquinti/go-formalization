import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Des.KeySizeError

def main : IO Unit := runTuple fun row => do
  let [width, value] := row | throw (IO.userError "expected native width and key size")
  return GoLean.Crypto.Des.keySizeError width.toNat value
