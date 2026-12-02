import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Ecdh

/-- Go 1.27.0 crypto/ecdh/nist.go:120–144 rejects encodings without
the uncompressed marker before constructing a key or calling a backend.
The input list represents both the original bytes and the cloned contents. -/
def nistNewPublicKey (boring : Bool) (backend : List (BitVec 8) → Except String α)
    (key : List (BitVec 8)) : Except String (List (BitVec 8) × α) :=
  match key with
  | [] => .error "crypto/ecdh: invalid public key"
  | marker :: _ =>
    if marker != 4#8 then .error "crypto/ecdh: invalid public key"
    else match backend key with
      | .error message => .error (if boring then "crypto/ecdh: invalid public key" else message)
      | .ok parsed => .ok (key, parsed)

theorem nistNewPublicKey_badMarker (boring : Bool)
    (backend : List (BitVec 8) → Except String α) (marker : BitVec 8)
    (rest : List (BitVec 8)) (invalid : marker ≠ 4#8) :
    nistNewPublicKey boring backend (marker :: rest) = .error "crypto/ecdh: invalid public key" := by
  simp [nistNewPublicKey, invalid]

theorem nistNewPublicKey_forwardsError
    (backend : List (BitVec 8) → Except String α) (rest : List (BitVec 8))
    (message : String) (failed : backend (4#8 :: rest) = .error message) :
    nistNewPublicKey false backend (4#8 :: rest) = .error message := by
  simp [nistNewPublicKey, failed]

end GoLean.Crypto.Ecdh
