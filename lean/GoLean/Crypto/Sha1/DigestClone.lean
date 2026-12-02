import GoLean.Crypto.Sha1.DigestReset

namespace GoLean.Crypto.Sha1

/-- Go 1.27.0 crypto/sha1/sha1.go:96–99. The two values represent the
original and the independently mutable copy of a nonnil receiver. -/
def digestClone (original : DigestResetState) : DigestResetState × DigestResetState :=
  (original, original)

theorem digestClone_snapshot (state : DigestResetState) :
    (digestClone state).2 = state := rfl

theorem digestClone_original (state : DigestResetState) :
    (digestClone state).1 = state := rfl

end GoLean.Crypto.Sha1
