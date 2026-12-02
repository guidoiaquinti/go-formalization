import GoLean.Crypto.Cipher.SliceForAppend

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm.go:134–143. This
implementation matches the slice extension in crypto/cipher. -/
def sliceForAppend := GoLean.Crypto.Cipher.sliceForAppend

theorem sliceForAppend_negative (backing : List (BitVec 8)) (length : Nat) (extra : Int)
    (negative : extra < 0) : sliceForAppend backing length extra = none :=
  GoLean.Crypto.Cipher.sliceForAppend_negative backing length extra negative

theorem sliceForAppend_allocates (backing : List (BitVec 8)) (length extra : Nat)
    (short : backing.length < length + extra) :
    sliceForAppend backing length extra =
      some ⟨backing.take length ++ List.replicate extra 0,
        (backing.take length ++ List.replicate extra 0).drop length, false⟩ :=
  GoLean.Crypto.Cipher.sliceForAppend_allocates backing length extra short

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
