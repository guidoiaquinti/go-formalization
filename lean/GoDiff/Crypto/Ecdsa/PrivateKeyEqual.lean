import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.PrivateKeyEqual

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [profile, a, b] := row | throw (IO.userError "expected scalar and profile")
  let pub : PublicKeyView := ⟨1, 2, 0⟩
  let peer : PublicKeyView := ⟨-1, 2, if profile == 2 || profile == 3 then 1 else 0⟩
  let scalar := if profile == 3 || profile == 4 then none else some a
  let peerScalar := if profile == 5 then none else some b
  let other := if profile == 0 then none else some (peer, peerScalar)
  match privateKeyEqual pub scalar other with
  | .error _ => return "panic"
  | .ok result => return toString result
