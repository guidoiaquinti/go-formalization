import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.X25519ScalarMult

def main : IO Unit := runTuple fun row => do
  let [scalar, point, size, dst] := row | throw (IO.userError "expected scalar, point and lengths")
  let output := GoLean.Crypto.Ecdh.x25519ScalarMult scalar.toNat point.toNat size.toNat dst.toNat
  return String.intercalate " " ("output" :: output.map toString)
