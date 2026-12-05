import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.GcmAuth

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def unpack (length : Int) (n : Int) : List (BitVec 8) :=
  (List.range length.toNat).map fun i => BitVec.ofNat 8 (n.toNat >>> (8 * (length.toNat - i - 1)))

def main : IO Unit := runTuple fun row => do
  match row with
  | [key, mask, outSize, cipherSize, cipher, aadSize, aad] =>
    let out := List.replicate outSize.toNat (0xa5 : BitVec 8)
    let key ← wordInput 128 key
    let mask ← wordInput 128 mask
    let ciphertext := unpack cipherSize cipher
    let additionalData := unpack aadSize aad
    let render : Option (List (BitVec 8)) → String := fun
      | none => "short"
      | some bytes => toString (bytes.foldl (fun value b => value * 256 + b.toNat) 0)
    let generic := render (gcmAuthGeneric out key mask ciphertext additionalData)
    let (approved, cipherResult) := GoLean.Crypto.Cipher.gcmAuth out key mask ciphertext additionalData
    return s!"{generic} {approved} {render cipherResult}"
  | _ => throw (IO.userError "expected key, mask and GCM authentication buffer profile")
