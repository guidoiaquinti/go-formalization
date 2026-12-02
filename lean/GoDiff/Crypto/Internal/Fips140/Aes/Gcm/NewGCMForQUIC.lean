import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.NewGCMForQUIC

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

def main : IO Unit := runTuple fun row => do
  match row with
  | keySize :: bytes =>
    let iv ← bytes.mapM (wordInput 8)
    let cipher := if keySize = 0 then none else some keySize.toNat
    return match newGCMForQUIC cipher iv with
    | .error outcome => outcome
    | .ok ((block, nonce, tag), state) =>
      s!"{block} {nonce} {tag} {state.ready} {state.noncePrefix} {state.mask} {state.next}"
  | _ => throw (IO.userError "expected key size and IV bytes")
