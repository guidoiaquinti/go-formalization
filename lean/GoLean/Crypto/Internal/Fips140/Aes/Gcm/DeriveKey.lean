import GoLean.Crypto.Internal.Fips140.Aes.Gcm.CMACMAC

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/ctrkdf.go:32–49.
The context has the same twelve-byte shape as the Go array. -/
def deriveKey (mac : CMACBytes → Option CMACBytes) (label : BitVec 8)
    (context : Vector (BitVec 8) 12) : Option CMACBytes := do
  let input := [0, 0, label, 0] ++ context.toList
  let first ← mac (input.set 1 1)
  let second ← mac (input.set 1 2)
  return first ++ second

theorem deriveKey_order (mac : CMACBytes → Option CMACBytes) (label : BitVec 8)
    (context : Vector (BitVec 8) 12) :
    deriveKey mac label context = (do
      let first ← mac ([0, 1, label, 0] ++ context.toList)
      let second ← mac ([0, 2, label, 0] ++ context.toList)
      return first ++ second) := rfl

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
