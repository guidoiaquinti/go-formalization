import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.PublicKeyCurve

open GoLean.Crypto.Ecdh

private def render (result : Except Unit CurveValue) : String :=
  match result with
  | .error _ => "panic"
  | .ok .nilInterface => "nil interface"
  | .ok .nilNist => "nil nist"
  | .ok .nilX25519 => "nil x25519"
  | .ok (.object identity) => s!"object {identity}"

private def renderPublicKey (key : Option (Option Nat)) : String :=
  match privateKeyPublicKey key with
  | .error _ => "panic"
  | .ok none => "nil pointer"
  | .ok (some identity) => s!"key {identity}"

private def renderPublic (key : Option (Option Nat)) : String :=
  match privateKeyPublic key with
  | .error _ => "panic"
  | .ok (.typedPublicKey none) => "typed nil"
  | .ok (.typedPublicKey (some identity)) => s!"typed key {identity}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [5] => return s!"{renderPublicKey none}|{renderPublic none}"
  | [6] => return s!"{renderPublicKey (some none)}|{renderPublic (some none)}"
  | [7, identity] =>
    let key := some (some identity.toNat)
    return s!"{renderPublicKey key}|{renderPublic key}"
  | _ => pure ()
  let curve ← match row with
    | [0] => pure none
    | [1] => pure (some CurveValue.nilInterface)
    | [2] => pure (some CurveValue.nilNist)
    | [3] => pure (some CurveValue.nilX25519)
    | [4, identity] => pure (some (CurveValue.object identity.toNat))
    | _ => throw (IO.userError "expected receiver and curve fixture")
  let publicResult := render (publicKeyCurve curve)
  let privateResult := render (privateKeyCurve curve)
  if publicResult != privateResult then
    throw (IO.userError "public and private curve accessors differ")
  return privateResult
