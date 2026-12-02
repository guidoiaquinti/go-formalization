import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.GcmAuthGeneric

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def unpack (length : Int) (n : Int) : List (BitVec 8) :=
  (List.range length.toNat).map fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length.toNat - i - 1)))

def main : IO Unit := runTuple fun row => do
  match row with
  | [key, mask, outSize, cipherSize, cipher, aadSize, aad] =>
    let out := List.replicate outSize.toNat (0xa5 : BitVec 8)
    let result := gcmAuthGeneric out (← wordInput 128 key) (← wordInput 128 mask)
      (unpack cipherSize cipher) (unpack aadSize aad)
    return match result with
    | none => "short"
    | some bytes => toString (bytes.foldl (fun value b => value * 256 + b.toNat) 0)
  | _ => throw (IO.userError "expected key, mask and GCM authentication buffer profile")
