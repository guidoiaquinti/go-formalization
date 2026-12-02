import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Ecdh.PrivateKeyBytes

open GoLean.Crypto.Internal.Fips140.Ecdh

def render : Except Unit (Option KeyByteSlice) → String
  | .error _ => "panic"
  | .ok none => "nil"
  | .ok (some slice) =>
    String.intercalate " " (s!"slice {slice.capacity} {slice.storage}" ::
      slice.bytes.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let key ← match row with
    | [0] => pure none
    | [1] => pure (some none)
    | 2 :: capacity :: storage :: bytes =>
      pure (some (some ⟨← bytes.mapM (wordInput 8), capacity.toNat, storage.toNat⟩))
    | _ => throw (IO.userError "expected nil receiver, nil slice or slice descriptor")
  let privateResult := render (privateKeyBytes key)
  let publicResult := render (publicKeyBytes key)
  if privateResult != publicResult then
    throw (IO.userError "key byte accessors disagree")
  return publicResult
