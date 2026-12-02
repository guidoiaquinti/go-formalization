import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.NewCBCDecrypter

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let [direction, length, size, kind, fips] := row | throw (IO.userError "expected CBC fixture")
  let constructor := if direction = 0 then newCBCEncrypter else newCBCDecrypter
  return match constructor length.toNat size (kind == 2) (fips == 1) (kind == 1) with
    | .invalidIV => "invalid"
    | .aes => "aes"
    | .prohibited => "prohibited"
    | .custom => "custom"
    | .generic => "generic"
