import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.GcmFallbackSeal

def main : IO Unit := runTuple fun row => do
  let [profile, size, data, nonceSize, tagSize, tweak] := row | throw (IO.userError "expected Seal profile")
  let plaintext := (List.range size.toNat).map
    (fun i => BitVec.ofNat 8 (data.toNat >>> (8 * (size.toNat - 1 - i))))
  let nonce := List.replicate (if profile == 4 then 0 else nonceSize.toNat) 0x37
  let encrypt := fun (bytes : List (BitVec 8)) =>
    bytes.set 0 ((bytes.headD 0) ^^^ BitVec.ofNat 8 tweak.toNat)
  match GoLean.Crypto.Cipher.gcmFallbackSeal encrypt nonceSize.toNat tagSize.toNat
      (profile == 2 || profile == 4) (profile == 3) [0xa5] nonce plaintext [0x42] with
  | .error message => return message
  | .ok result => return toString (result.foldl (fun n b => n * 256 + b.toNat) 0)
