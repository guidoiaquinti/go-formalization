import GoLean.Crypto.Internal.Fips140.Aes.BlockSize

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm.go:31–46.
Models validation and the state written to the supplied destination.
The AES block is opaque and platform-specific initialization is delegated. -/
def newGCM (destination : Bool) (cipher : Option Nat) (nonce tag : Int) :
    Except String (Nat × Int × Int) :=
  if tag < 12 ∨ 16 < tag then .error "tag"
  else if nonce ≤ 0 then .error "nonce"
  else if GoLean.Crypto.Internal.Fips140.Aes.blockSize cipher != 16 then .error "block size"
  else match destination, cipher with
  | true, some block => .ok (block, nonce, tag)
  | _, _ => .error "nil"

theorem newGCM_tag_first (destination : Bool) (cipher : Option Nat) (nonce tag : Int)
    (invalid : tag < 12 ∨ 16 < tag) :
    newGCM destination cipher nonce tag = .error "tag" := by
  simp [newGCM, invalid]

theorem newGCM_valid (destination : Bool) (cipher : Option Nat) (nonce tag : Int)
    (validTag : ¬ (tag < 12 ∨ 16 < tag)) (validNonce : ¬ nonce ≤ 0) :
    newGCM destination cipher nonce tag =
      match destination, cipher with
      | true, some block => .ok (block, nonce, tag)
      | _, _ => .error "nil" := by
  simp [newGCM, validTag, validNonce, GoLean.Crypto.Internal.Fips140.Aes.blockSize]

theorem newGCM_invalidNonce (destination : Bool) (cipher : Option Nat) (nonce tag : Int)
    (validTag : ¬ (tag < 12 ∨ 16 < tag)) (invalid : nonce ≤ 0) :
    newGCM destination cipher nonce tag = .error "nonce" := by
  simp [newGCM, validTag, invalid]

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm.go:22–25 supplies
a fresh destination. The result projects the state reachable through it. -/
def newGCMPublic (cipher : Option Nat) (nonce tag : Int) :
    Except String (Nat × Int × Int) :=
  newGCM true cipher nonce tag

theorem newGCMPublic_freshDestination (cipher : Option Nat) (nonce tag : Int) :
    newGCMPublic cipher nonce tag = newGCM true cipher nonce tag := rfl

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
