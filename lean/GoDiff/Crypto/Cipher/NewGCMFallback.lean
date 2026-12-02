import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.NewGCMFallback

open GoLean.Crypto.Cipher

def main : IO Unit := runTuple fun row => do
  let [kind, nonce, tag] := row | throw (IO.userError "expected fallback profile")
  return match newGCMFallback nonce tag (kind ≥ 2) (if kind = 0 then 16 else 8) with
    | .invalidTag => "tag"
    | .invalidNonce => "nonce"
    | .custom n t => s!"custom:{n}:{t}"
    | .invalidBlock => "block"
    | .initialized n t => s!"fallback:{n}:{t}"
