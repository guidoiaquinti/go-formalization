import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.PublicKeyEqual

open GoLean.Crypto.Ecdh

def main : IO Unit := runTuple fun row => do
  let (left, right) ← match row with
    | [0] => pure (none, none)
    | [1] => pure (none, some (some ⟨0, []⟩))
    | [2] => pure (some ⟨0, []⟩, some none)
    | [3] => pure (some ⟨0, []⟩, none)
    | 4 :: ac :: bc :: size :: bytes => do
      let data ← bytes.mapM (wordInput 8)
      pure (some ⟨ac.toNat, data.take size.toNat⟩,
        some (some ⟨bc.toNat, data.drop size.toNat⟩))
    | _ => throw (IO.userError "expected key comparison fixture")
  let render (result : Except Unit Bool) := match result with
    | .error _ => "panic"
    | .ok value => toString value
  let publicResult := render (publicKeyEqual left right)
  let privateResult := render (privateKeyEqual left right)
  if publicResult != privateResult then
    throw (IO.userError "public and private equality models disagree")
  return privateResult
