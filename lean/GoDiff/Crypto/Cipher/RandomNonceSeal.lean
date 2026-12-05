import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.RandomNonceSeal

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let [profile, size] := row | throw (IO.userError "expected alias profile and plaintext size")
  let plaintext : List (BitVec 8) := List.replicate size.toNat 0x31
  let backend := fun _ (data : List (BitVec 8)) (_ : List (BitVec 8)) =>
    (List.replicate 12 0x12, data ++ List.replicate 16 0x16)
  match randomNonceSeal (if profile == 4 then 1 else 0)
      (profile == 2 || profile == 4) (profile == 3) (profile == 1) [0xa5] plaintext [0x42] backend with
  | .error message => return message
  | .ok result => return s!"{result.length} {result.headD 0 |>.toNat} {(result.drop 1).headD 0 |>.toNat}"
