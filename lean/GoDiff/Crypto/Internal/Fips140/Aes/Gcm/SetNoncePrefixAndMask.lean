import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.SetNoncePrefixAndMask

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

def main : IO Unit := runTuple fun row => do
  match row with
  | profile :: bytes =>
    let nonce ← bytes.mapM (wordInput 8)
    let receiver := if profile = 0 then none else some (NonceMaskState.mk (profile = 2) 7 11 19)
    return match setNoncePrefixAndMask receiver nonce with
    | .error outcome => outcome
    | .ok state => s!"{state.ready} {state.noncePrefix} {state.mask} {state.next}"
  | _ => throw (IO.userError "expected receiver profile followed by nonce bytes")
