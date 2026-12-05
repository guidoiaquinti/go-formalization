import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.DeriveCounter

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def unpack (length : Nat) (n : Int) : List (BitVec 8) :=
  (List.range length).map (fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length - 1 - i))))

def main : IO Unit := runTuple fun row => do
  match row with
  | [key, length, nonce, initial] =>
    let hashKey ← wordInput 128 key
    let bytes := unpack length.toNat nonce
    let generic := deriveCounterGeneric hashKey bytes
    let cipher := GoLean.Crypto.Cipher.deriveCounter hashKey (← wordInput 128 initial) bytes
    return s!"{generic.toNat} {cipher.toNat}"
  | _ => throw (IO.userError "expected GHASH key, nonce length and nonce")
