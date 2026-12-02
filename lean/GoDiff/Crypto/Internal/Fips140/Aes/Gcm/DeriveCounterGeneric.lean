import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.DeriveCounterGeneric

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def unpack (length : Nat) (n : Int) : List (BitVec 8) :=
  (List.range length).map (fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length - 1 - i))))

def main : IO Unit := runTuple fun row => do
  match row with
  | [key, length, nonce] =>
    return toString (deriveCounterGeneric (← wordInput 128 key) (unpack length.toNat nonce)).toNat
  | _ => throw (IO.userError "expected GHASH key, nonce length and nonce")
