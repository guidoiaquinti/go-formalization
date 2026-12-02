import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Cipher.CbcEncrypterBlockSize

open GoLean.Crypto.Cipher

private def render (result : Except Unit Int) : String :=
  match result with
  | .error _ => "panic"
  | .ok size => toString size

def main : IO Unit := runTuple fun row => do
  let cached ← match row with
    | [0] => pure none
    | [1, value] => pure (some value)
    | _ => throw (IO.userError "expected receiver fixture")
  return render (cbcEncrypterBlockSize cached) ++ "|" ++ render (cbcDecrypterBlockSize cached)
