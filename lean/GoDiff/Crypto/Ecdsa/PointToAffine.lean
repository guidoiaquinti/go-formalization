import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.PointToAffine

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let bits :: raw := row | throw (IO.userError "expected curve bit size and point encoding")
  return match pointToAffine bits.toNat (raw.map Int.toNat) with
  | .error problem => problem
  | .ok (x, y) => s!"{x} {y}"
