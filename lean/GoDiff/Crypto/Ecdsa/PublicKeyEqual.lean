import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.PublicKeyEqual

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [x, y, curve, mode, u, v, otherCurve] := row |
    throw (IO.userError "expected key profiles")
  let b := if mode == 0 then none else some (PublicKeyView.mk u v otherCurve.toNat)
  return toString (publicKeyEqual ⟨x, y, curve.toNat⟩ b)
