import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.NewCTR

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let [length, size, kind, fips] := row | throw (IO.userError "expected CTR profile")
  return match newCTR length.toNat size (kind == 2) (fips == 1) (kind == 1) with
    | .aes => "aes"
    | .aesInvalid => "aes-invalid"
    | .prohibited => "prohibited"
    | .custom => "custom"
    | .invalidIV => "invalid"
    | .generic => "generic"
