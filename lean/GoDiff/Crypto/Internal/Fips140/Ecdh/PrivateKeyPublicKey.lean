import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Ecdh.PrivateKeyPublicKey

open GoLean.Crypto.Internal.Fips140.Ecdh

def main : IO Unit := runTuple fun row => do
  let receiver ← match row with
    | [0] => pure none
    | [1, owner] => pure (some owner.toNat)
    | _ => throw (IO.userError "expected nil receiver or owner identity")
  match privateKeyPublicKey receiver with
  | .error _ => return "panic"
  | .ok (.publicKey owner) => return s!"embedded {owner}"
