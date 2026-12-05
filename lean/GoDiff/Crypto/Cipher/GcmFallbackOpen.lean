import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.GcmFallbackOpen

def main : IO Unit := runTuple fun row => do
  let [profile, size, data, nonceSize, tagSize, tweak] := row |
    throw (IO.userError "expected Open profile")
  let framed := (List.range size.toNat).map
    (fun i => BitVec.ofNat 8 (data.toNat >>> (8 * (size.toNat - 1 - i))))
  let nonce := List.replicate (if profile == 4 then 0 else nonceSize.toNat) 0x37
  let encrypt := fun (bytes : List (BitVec 8)) =>
    bytes.set 0 ((bytes.headD 0) ^^^ BitVec.ofNat 8 tweak.toNat)
  match GoLean.Crypto.Cipher.gcmFallbackOpen encrypt nonceSize.toNat tagSize.toNat
      (profile == 2 || profile == 4) (profile == 3) [0xa5] nonce framed [0x42] with
  | .panic message => return message
  | .rejected cleared => return s!"rejected {cleared.length} {cleared.all (· == 0)}"
  | .opened result => return toString (result.foldl (fun n b => n * 256 + b.toNat) 0)
