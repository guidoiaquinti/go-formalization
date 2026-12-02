import GoLean.Crypto.Md5.DigestReset

namespace GoLean.Crypto.Md5

/-- Go 1.27.0 crypto/md5/md5.go:107–110. The two values represent the
original and the independently mutable copy of a nonnil receiver. -/
def digestClone (original : DigestResetState) : DigestResetState × DigestResetState :=
  (original, original)

theorem digestClone_snapshot (state : DigestResetState) :
    (digestClone state).2 = state := rfl

theorem digestClone_original (state : DigestResetState) :
    (digestClone state).1 = state := rfl

end GoLean.Crypto.Md5
