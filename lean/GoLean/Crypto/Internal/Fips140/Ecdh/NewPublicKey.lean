import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Ecdh

def invalidPublicKey := "crypto/ecdh: invalid public key"

/-- Go 1.27.0 crypto/internal/fips140/ecdh/ecdh.go:216–231.
The parser provides the delegated validation outcome. The returned list
represents the cloned encoding; storage independence is checked in Go. -/
def newPublicKey (curve : Nat) (parse : List (BitVec 8) → Except String Unit)
    (key : List (BitVec 8)) : Except String (Nat × List (BitVec 8)) :=
  match key with
  | [] => .error invalidPublicKey
  | marker :: _ =>
    if marker != 4#8 then .error invalidPublicKey
    else (parse key).map fun _ => (curve, key)

theorem newPublicKey_badMarker (curve : Nat) (parse : List (BitVec 8) → Except String Unit)
    (marker : BitVec 8) (rest : List (BitVec 8)) (invalid : marker ≠ 4#8) :
    newPublicKey curve parse (marker :: rest) = .error invalidPublicKey := by
  simp [newPublicKey, invalid]

theorem newPublicKey_valid (curve : Nat) (parse : List (BitVec 8) → Except String Unit)
    (rest : List (BitVec 8)) (valid : parse (4#8 :: rest) = .ok ()) :
    newPublicKey curve parse (4#8 :: rest) = .ok (curve, 4#8 :: rest) := by
  simp [newPublicKey, valid, Except.map]

theorem newPublicKey_parseError (curve : Nat) (parse : List (BitVec 8) → Except String Unit)
    (rest : List (BitVec 8)) (message : String) (failed : parse (4#8 :: rest) = .error message) :
    newPublicKey curve parse (4#8 :: rest) = .error message := by
  simp [newPublicKey, failed, Except.map]

end GoLean.Crypto.Internal.Fips140.Ecdh
