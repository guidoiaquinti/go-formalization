import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.NonceSize

open GoLean.Crypto.Cipher

private def render (result : Except Unit Int) : String :=
  match result with
  | .error _ => "panic"
  | .ok size => toString size

def main : IO Unit := runTuple fun row => do
  let (nonce, tag) ← match row with
    | [0] => pure (none, none)
    | [1, nonce, tag] => pure (some nonce, some tag)
    | _ => throw (IO.userError "expected receiver fixture")
  return render (gcmFallbackNonceSize nonce) ++ "|" ++ render (gcmFallbackOverhead tag) ++ "|" ++
    render (GoLean.Crypto.Internal.Fips140.Aes.Gcm.gcmNonceSize nonce) ++ "|" ++
    render (GoLean.Crypto.Internal.Fips140.Aes.Gcm.gcmOverhead tag)
