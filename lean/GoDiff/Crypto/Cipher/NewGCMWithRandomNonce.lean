import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.NewGCMWithRandomNonce

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let [kind] := row | throw (IO.userError "expected block kind")
  let block := if kind < 2 then RandomNonceBlock.nonAES
    else if kind = 2 then .nilAES else .aes
  return match newGCMWithRandomNonce block with
    | .rejected => "rejected"
    | .nilPanic => "panic"
    | .wrapper nonce overhead => s!"ok:{nonce}:{overhead}"
