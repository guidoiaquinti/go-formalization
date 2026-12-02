import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.NewGCM

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def render : Except String (Nat × Int × Int) → String
  | .error outcome => outcome
  | .ok (block, n, t) => s!"{block} {n} {t}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [destination, keySize, nonce, tag] =>
    let cipher := if keySize = 0 then none else some keySize.toNat
    let direct := render (newGCM (destination == 1) cipher nonce tag)
    let exported := render (newGCMPublic cipher nonce tag)
    return s!"{direct}|{exported}"
  | _ => throw (IO.userError "expected destination, key size, nonce size and tag size")
