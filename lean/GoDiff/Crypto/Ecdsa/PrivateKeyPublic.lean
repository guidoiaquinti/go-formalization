import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.PrivateKeyPublic

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [profile] := row | throw (IO.userError "expected receiver profile")
  match privateKeyPublic (if profile < 0 then none else some profile.toNat) with
  | .error _ => return "panic"
  | .ok (.ecdsaPointer owner) => return s!"embedded ECDSA pointer {owner}"
