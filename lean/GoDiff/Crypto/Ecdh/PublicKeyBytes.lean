import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.PublicKeyBytes

def main : IO Unit := runTuple fun row => do
  let encoding ← match row with
    | [0] => pure none
    | 1 :: bytes => some <$> bytes.mapM (wordInput 8)
    | _ => throw (IO.userError "expected nil receiver or key bytes")
  let publicResult := GoLean.Crypto.Ecdh.publicKeyBytes encoding
  let privateResult := GoLean.Crypto.Ecdh.privateKeyBytes encoding
  match publicResult, privateResult with
  | .error _, .error _ => return "panic"
  | .ok publicBytes, .ok privateBytes =>
    if publicBytes != privateBytes then
      throw (IO.userError "public and private key encoding models differ")
    return String.intercalate " " ("ok" :: privateBytes.map (fun b => toString b.toNat))
  | _, _ => throw (IO.userError "public and private key encoding models differ")
