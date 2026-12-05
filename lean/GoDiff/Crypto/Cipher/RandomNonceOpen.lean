import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.RandomNonceOpen

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let [profile, size] := row | throw (IO.userError "expected alias profile and plaintext size")
  let nonce : List (BitVec 8) := List.replicate 12 0x12
  let body : List (BitVec 8) := List.replicate (16 + size.toNat) 0x16
  let backend := fun n b aad =>
    if n == nonce && b == body && aad == [0x42] && profile != 5 then
      some (List.replicate size.toNat 0x31)
    else none
  let framed := if profile == 6 then (nonce ++ body).take 27 else nonce ++ body
  match randomNonceOpen (if profile == 4 then 1 else 0)
      (profile == 2 || profile == 4) (profile == 3) [0xa5] framed [0x42] backend with
  | .error (.panic message) => return message
  | .error .authentication => return "authentication failure"
  | .ok result => return s!"{result.length} {result.headD 0 |>.toNat}"
