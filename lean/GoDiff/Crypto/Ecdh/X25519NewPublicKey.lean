import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.X25519NewPublicKey

open GoLean.Crypto.Ecdh

private def render (result : Except String (Bool × List (BitVec 8))) : String :=
  match result with
  | .error message => message
  | .ok (present, key) =>
    String.intercalate " " (toString present :: key.map (fun b => toString b.toNat))

private def renderPrivate (result : Except String (Bool × List (BitVec 8) × List (BitVec 8))) : String :=
  match result with
  | .error message => message
  | .ok (present, key, derived) =>
    render (.ok (present, key)) ++ "/" ++ String.intercalate " " (derived.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let mode :: bytes := row | throw (IO.userError "expected enforcement mode and encoding")
  let key ← bytes.mapM (wordInput 8)
  let enforced := mode == 1
  let derive := fun scalar point => point ++ scalar
  let privatePresent := renderPrivate (x25519NewPrivateKey derive enforced true key)
  let privateAbsent := renderPrivate (x25519NewPrivateKey derive enforced false key)
  return s!"{render (x25519NewPublicKey enforced true key)}|{render (x25519NewPublicKey enforced false key)}|{privatePresent}|{privateAbsent}"
