import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.NewGCMWithNonceSize
import GoLean.Crypto.Cipher.NewGCMWithTagSize

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let fips :: kind :: rest := row | throw (IO.userError "expected GCM profile")
  let aes := kind == 0
  let custom := kind == 3 || kind == 4
  let size := if kind == 1 then 16 else 8
  let result := match rest with
    | [] => some (newGCM (fips = 1) aes custom size)
    | [nonce] => newGCMWithNonceSize (fips = 1) aes custom size nonce
    | [_, tag] => newGCMWithTagSize (fips = 1) aes custom size tag
    | _ => none
  let some (route, parameters) := result |
    return if rest.length = 2 then "invalid-tag" else "invalid-nonce"
  let name := match route with
    | .prohibited => "prohibited"
    | .aes => "aes"
    | .custom => if kind == 4 then "custom-error" else "custom"
    | .fallback => "fallback"
    | .invalidBlock => "invalid"
  return match parameters with
    | none => name
    | some (nonce, tag) => s!"{name}:{nonce}:{tag}"
