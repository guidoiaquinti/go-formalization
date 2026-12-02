import GoLean.Crypto.Md5.DigestReset

namespace GoLean.Crypto.Md5

/-- Go 1.27.0 crypto/md5/md5.go:168–173. A checksum function consumes the
copied receiver by value. List append models the resulting bytes. -/
def digestSum (checksum : DigestResetState → List (BitVec 8))
    (initial : List (BitVec 8)) (state : DigestResetState) :
    List (BitVec 8) × DigestResetState :=
  let copy := state
  (initial ++ checksum copy, state)

theorem digestSum_preservesPrefix (checksum : DigestResetState → List (BitVec 8))
    (initial : List (BitVec 8)) (state : DigestResetState) :
    (digestSum checksum initial state).1.take initial.length = initial := by
  simp [digestSum]

theorem digestSum_preservesReceiver (checksum : DigestResetState → List (BitVec 8))
    (initial : List (BitVec 8)) (state : DigestResetState) :
    (digestSum checksum initial state).2 = state := rfl

end GoLean.Crypto.Md5
